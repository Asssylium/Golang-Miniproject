package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/Asssylium/golang-capstone/internal/asset/models"
	"github.com/Asssylium/golang-capstone/internal/asset/repository"
	"github.com/Asssylium/golang-capstone/internal/common/errors"
	"github.com/Asssylium/golang-capstone/pkg/httpclient"
)

// AssetService handles asset business logic
type AssetService struct {
	repo           *repository.AssetRepository
	httpClient     *httpclient.Client
	authServiceURL string
	teamServiceURL string
}

// NewAssetService creates a new asset service
func NewAssetService(repo *repository.AssetRepository, authServiceURL, teamServiceURL string) *AssetService {
	return &AssetService{
		repo:           repo,
		httpClient:     httpclient.NewClient(),
		authServiceURL: authServiceURL,
		teamServiceURL: teamServiceURL,
	}
}

// --- Folder Operations ---

// CreateFolder creates a new folder
func (s *AssetService) CreateFolder(ctx context.Context, req *models.CreateFolderRequest, ownerID string) (*models.Folder, error) {
	// Validate input
	if req.FolderName == "" {
		return nil, errors.NewBadRequestError("Folder name is required")
	}

	if len(req.FolderName) < 1 || len(req.FolderName) > 100 {
		return nil, errors.NewBadRequestError("Folder name must be between 1 and 100 characters")
	}

	// If parent folder is specified, verify it exists and user has write access
	if req.ParentFolderID != nil && *req.ParentFolderID != "" {
		parentFolder, err := s.repo.GetFolderByID(*req.ParentFolderID)
		if err != nil {
			return nil, errors.NewInternalServerError("Failed to get parent folder", err)
		}
		if parentFolder == nil {
			return nil, errors.NewNotFoundError("Parent folder not found")
		}

		// Check write access
		if !s.hasWriteAccess(parentFolder.OwnerID, *req.ParentFolderID, "folder", ownerID) {
			return nil, errors.NewForbiddenError("No write access to parent folder")
		}
	}

	// Create folder
	folder := &models.Folder{
		FolderName:     req.FolderName,
		OwnerID:        ownerID,
		ParentFolderID: req.ParentFolderID,
	}

	if err := s.repo.CreateFolder(folder); err != nil {
		return nil, errors.NewInternalServerError("Failed to create folder", err)
	}

	return folder, nil
}

// GetFolder retrieves a folder by ID
func (s *AssetService) GetFolder(ctx context.Context, folderID, userID string) (*models.FolderWithNotes, error) {
	folder, err := s.repo.GetFolderByID(folderID)
	if err != nil {
		return nil, errors.NewInternalServerError("Failed to get folder", err)
	}
	if folder == nil {
		return nil, errors.NewNotFoundError("Folder not found")
	}

	// Check read access
	if !s.hasReadAccess(folder.OwnerID, folderID, "folder", userID) {
		return nil, errors.NewForbiddenError("No access to this folder")
	}

	// Get notes in folder
	notes, err := s.repo.GetNotesByFolder(folderID)
	if err != nil {
		return nil, errors.NewInternalServerError("Failed to get notes", err)
	}

	notesSlice := make([]models.Note, 0)
	for _, note := range notes {
		notesSlice = append(notesSlice, *note)
	}

	return &models.FolderWithNotes{
		Folder: *folder,
		Notes:  notesSlice,
	}, nil
}

// ListFolders retrieves all folders accessible by a user
func (s *AssetService) ListFolders(ctx context.Context, userID string) ([]*models.Folder, error) {
	// Get user's own folders
	folders, err := s.repo.GetFoldersByOwner(userID)
	if err != nil {
		return nil, errors.NewInternalServerError("Failed to list folders", err)
	}

	return folders, nil
}

// UpdateFolder updates a folder
func (s *AssetService) UpdateFolder(ctx context.Context, folderID string, req *models.UpdateFolderRequest, userID string) error {
	// Validate input
	if req.FolderName == "" {
		return errors.NewBadRequestError("Folder name is required")
	}

	// Get folder
	folder, err := s.repo.GetFolderByID(folderID)
	if err != nil {
		return errors.NewInternalServerError("Failed to get folder", err)
	}
	if folder == nil {
		return errors.NewNotFoundError("Folder not found")
	}

	// Check write access
	if !s.hasWriteAccess(folder.OwnerID, folderID, "folder", userID) {
		return errors.NewForbiddenError("No write access to this folder")
	}

	// Update folder
	folder.FolderName = req.FolderName
	if err := s.repo.UpdateFolder(folder); err != nil {
		return errors.NewInternalServerError("Failed to update folder", err)
	}

	return nil
}

// DeleteFolder deletes a folder
func (s *AssetService) DeleteFolder(ctx context.Context, folderID, userID string) error {
	// Get folder
	folder, err := s.repo.GetFolderByID(folderID)
	if err != nil {
		return errors.NewInternalServerError("Failed to get folder", err)
	}
	if folder == nil {
		return errors.NewNotFoundError("Folder not found")
	}

	// Only owner can delete
	if folder.OwnerID != userID {
		return errors.NewForbiddenError("Only the owner can delete this folder")
	}

	// Delete all permissions for this folder
	if err := s.repo.RevokeAllPermissionsForResource("folder", folderID); err != nil {
		return errors.NewInternalServerError("Failed to revoke permissions", err)
	}

	// Delete folder (notes will be cascade deleted)
	if err := s.repo.DeleteFolder(folderID); err != nil {
		return errors.NewInternalServerError("Failed to delete folder", err)
	}

	return nil
}

// --- Note Operations ---

// CreateNote creates a new note
func (s *AssetService) CreateNote(ctx context.Context, req *models.CreateNoteRequest, ownerID string) (*models.Note, error) {
	// Validate input
	if req.NoteName == "" {
		return nil, errors.NewBadRequestError("Note name is required")
	}

	if req.FolderID == "" {
		return nil, errors.NewBadRequestError("Folder ID is required")
	}

	// Verify folder exists and user has write access
	folder, err := s.repo.GetFolderByID(req.FolderID)
	if err != nil {
		return nil, errors.NewInternalServerError("Failed to get folder", err)
	}
	if folder == nil {
		return nil, errors.NewNotFoundError("Folder not found")
	}

	// Check write access to folder
	if !s.hasWriteAccess(folder.OwnerID, req.FolderID, "folder", ownerID) {
		return nil, errors.NewForbiddenError("No write access to this folder")
	}

	// Create note
	note := &models.Note{
		NoteName: req.NoteName,
		Content:  req.Content,
		FolderID: req.FolderID,
		OwnerID:  ownerID,
	}

	if err := s.repo.CreateNote(note); err != nil {
		return nil, errors.NewInternalServerError("Failed to create note", err)
	}

	return note, nil
}

// GetNote retrieves a note by ID
func (s *AssetService) GetNote(ctx context.Context, noteID, userID string) (*models.Note, error) {
	note, err := s.repo.GetNoteByID(noteID)
	if err != nil {
		return nil, errors.NewInternalServerError("Failed to get note", err)
	}
	if note == nil {
		return nil, errors.NewNotFoundError("Note not found")
	}

	// Check read access
	if !s.hasReadAccess(note.OwnerID, noteID, "note", userID) {
		// Check if user has access to parent folder
		folder, _ := s.repo.GetFolderByID(note.FolderID)
		if folder != nil && s.hasReadAccess(folder.OwnerID, note.FolderID, "folder", userID) {
			return note, nil
		}
		return nil, errors.NewForbiddenError("No access to this note")
	}

	return note, nil
}

// UpdateNote updates a note
func (s *AssetService) UpdateNote(ctx context.Context, noteID string, req *models.UpdateNoteRequest, userID string) error {
	// Validate input
	if req.NoteName == "" {
		return errors.NewBadRequestError("Note name is required")
	}

	// Get note
	note, err := s.repo.GetNoteByID(noteID)
	if err != nil {
		return errors.NewInternalServerError("Failed to get note", err)
	}
	if note == nil {
		return errors.NewNotFoundError("Note not found")
	}

	// Check write access
	if !s.hasWriteAccess(note.OwnerID, noteID, "note", userID) {
		// Check folder write access
		folder, _ := s.repo.GetFolderByID(note.FolderID)
		if folder == nil || !s.hasWriteAccess(folder.OwnerID, note.FolderID, "folder", userID) {
			return errors.NewForbiddenError("No write access to this note")
		}
	}

	// Update note
	note.NoteName = req.NoteName
	note.Content = req.Content
	if err := s.repo.UpdateNote(note); err != nil {
		return errors.NewInternalServerError("Failed to update note", err)
	}

	return nil
}

// DeleteNote deletes a note
func (s *AssetService) DeleteNote(ctx context.Context, noteID, userID string) error {
	// Get note
	note, err := s.repo.GetNoteByID(noteID)
	if err != nil {
		return errors.NewInternalServerError("Failed to get note", err)
	}
	if note == nil {
		return errors.NewNotFoundError("Note not found")
	}

	// Only owner can delete
	if note.OwnerID != userID {
		return errors.NewForbiddenError("Only the owner can delete this note")
	}

	// Delete all permissions for this note
	if err := s.repo.RevokeAllPermissionsForResource("note", noteID); err != nil {
		return errors.NewInternalServerError("Failed to revoke permissions", err)
	}

	// Delete note
	if err := s.repo.DeleteNote(noteID); err != nil {
		return errors.NewInternalServerError("Failed to delete note", err)
	}

	return nil
}

// --- Sharing Operations ---

// ShareResource shares a folder or note with a user
func (s *AssetService) ShareResource(ctx context.Context, req *models.ShareResourceRequest, granterID string) error {
	// Validate input
	if req.ResourceType != "folder" && req.ResourceType != "note" {
		return errors.NewBadRequestError("Resource type must be 'folder' or 'note'")
	}

	if req.PermissionLevel != "read" && req.PermissionLevel != "write" {
		return errors.NewBadRequestError("Permission level must be 'read' or 'write'")
	}

	// Verify resource exists and granter is owner
	var ownerID string
	if req.ResourceType == "folder" {
		folder, err := s.repo.GetFolderByID(req.ResourceID)
		if err != nil {
			return errors.NewInternalServerError("Failed to get folder", err)
		}
		if folder == nil {
			return errors.NewNotFoundError("Folder not found")
		}
		ownerID = folder.OwnerID
	} else {
		note, err := s.repo.GetNoteByID(req.ResourceID)
		if err != nil {
			return errors.NewInternalServerError("Failed to get note", err)
		}
		if note == nil {
			return errors.NewNotFoundError("Note not found")
		}
		ownerID = note.OwnerID
	}

	// Only owner can share
	if ownerID != granterID {
		return errors.NewForbiddenError("Only the owner can share this resource")
	}

	// Cannot share with yourself
	if req.GrantToUserID == granterID {
		return errors.NewBadRequestError("Cannot share with yourself")
	}

	// Verify target user exists
	if _, err := s.getUserFromAuthService(req.GrantToUserID); err != nil {
		return errors.NewBadRequestError("Target user not found")
	}

	// Check if permission already exists
	existingPerm, _ := s.repo.GetUserPermission(req.ResourceType, req.ResourceID, req.GrantToUserID)
	if existingPerm != nil {
		return errors.NewConflictError("Permission already exists for this user")
	}

	// Grant permission
	permission := &models.Permission{
		ResourceType:    req.ResourceType,
		ResourceID:      req.ResourceID,
		GrantedToUserID: req.GrantToUserID,
		GrantedByUserID: granterID,
		PermissionLevel: req.PermissionLevel,
	}

	if err := s.repo.GrantPermission(permission); err != nil {
		return errors.NewInternalServerError("Failed to grant permission", err)
	}

	// If sharing a folder, automatically share all notes inside
	if req.ResourceType == "folder" {
		notes, err := s.repo.GetNotesByFolder(req.ResourceID)
		if err == nil {
			for _, note := range notes {
				// Check if note permission already exists
				noteExisting, _ := s.repo.GetUserPermission("note", note.NoteID, req.GrantToUserID)
				if noteExisting == nil {
					notePerm := &models.Permission{
						ResourceType:    "note",
						ResourceID:      note.NoteID,
						GrantedToUserID: req.GrantToUserID,
						GrantedByUserID: granterID,
						PermissionLevel: req.PermissionLevel,
					}
					s.repo.GrantPermission(notePerm)
				}
			}
		}
	}

	return nil
}

// RevokeAccess revokes access to a resource
func (s *AssetService) RevokeAccess(ctx context.Context, permissionID, userID string) error {
	// Get permission
	permission, err := s.repo.GetPermission(permissionID)
	if err != nil {
		return errors.NewInternalServerError("Failed to get permission", err)
	}
	if permission == nil {
		return errors.NewNotFoundError("Permission not found")
	}

	// Verify user is the one who granted the permission (owner)
	var ownerID string
	if permission.ResourceType == "folder" {
		folder, err := s.repo.GetFolderByID(permission.ResourceID)
		if err != nil || folder == nil {
			return errors.NewInternalServerError("Failed to get folder", err)
		}
		ownerID = folder.OwnerID
	} else {
		note, err := s.repo.GetNoteByID(permission.ResourceID)
		if err != nil || note == nil {
			return errors.NewInternalServerError("Failed to get note", err)
		}
		ownerID = note.OwnerID
	}

	if ownerID != userID {
		return errors.NewForbiddenError("Only the owner can revoke access")
	}

	// Revoke permission
	if err := s.repo.RevokePermission(permissionID); err != nil {
		return errors.NewInternalServerError("Failed to revoke permission", err)
	}

	return nil
}

// GetSharedWithMe retrieves all resources shared with a user
func (s *AssetService) GetSharedWithMe(ctx context.Context, userID string) ([]*models.SharedResource, error) {
	resources, err := s.repo.GetSharedWithUser(userID)
	if err != nil {
		return nil, errors.NewInternalServerError("Failed to get shared resources", err)
	}
	return resources, nil
}

// --- Permission Checking ---

// hasReadAccess checks if user has read access to a resource
func (s *AssetService) hasReadAccess(ownerID, resourceID, resourceType, userID string) bool {
	// Owner always has access
	if ownerID == userID {
		return true
	}

	// Check explicit permission
	perm, _ := s.repo.GetUserPermission(resourceType, resourceID, userID)
	if perm != nil {
		return true
	}

	// TODO: Check if user is a manager of resource owner's team (manager oversight)
	// This would require calling team service to check team membership

	return false
}

// hasWriteAccess checks if user has write access to a resource
func (s *AssetService) hasWriteAccess(ownerID, resourceID, resourceType, userID string) bool {
	// Owner always has write access
	if ownerID == userID {
		return true
	}

	// Check explicit write permission
	perm, _ := s.repo.GetUserPermission(resourceType, resourceID, userID)
	if perm != nil && perm.PermissionLevel == "write" {
		return true
	}

	return false
}

// getUserFromAuthService retrieves user info from Auth Service
func (s *AssetService) getUserFromAuthService(userID string) (*map[string]interface{}, error) {
	url := fmt.Sprintf("%s/auth/users/%s", s.authServiceURL, userID)

	body, statusCode, err := s.httpClient.Get(url, nil)
	if err != nil {
		return nil, err
	}

	if statusCode != http.StatusOK {
		return nil, fmt.Errorf("auth service returned status %d", statusCode)
	}

	var user map[string]interface{}
	if err := json.Unmarshal(body, &user); err != nil {
		return nil, fmt.Errorf("failed to unmarshal user: %w", err)
	}

	return &user, nil
}
