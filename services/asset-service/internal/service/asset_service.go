// Package service contains business logic for the asset-service.
// It enforces RBAC:
//   - Owners always have full write access.
//   - Shared users have the permission level they were granted.
//   - Managers have implicit read-only access to all assets owned by their team members.
//
// Access control lookups are cached in Redis under key asset:{id}:acl:{userID}
// to reduce repeated DB hits (write-through / invalidated on share/revoke).
package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"capstone/asset-service/internal/model"
	"capstone/asset-service/internal/repository"
	"capstone/pkg/events"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

var (
	ErrNotFound   = errors.New("asset not found")
	ErrForbidden  = errors.New("access denied")
	ErrBadRequest = errors.New("bad request")
)

const aclCacheTTL = 5 * time.Minute

// AssetService handles all folder and note operations.
type AssetService interface {
	// Folders
	CreateFolder(ctx context.Context, ownerID, name string) (*model.Folder, error)
	GetFolder(ctx context.Context, callerID, callerRole, folderID string) (*model.Folder, error)
	ListFolders(ctx context.Context, callerID string) ([]model.Folder, error)
	UpdateFolder(ctx context.Context, callerID, folderID, name string) (*model.Folder, error)
	DeleteFolder(ctx context.Context, callerID, folderID string) error
	ShareFolder(ctx context.Context, callerID, folderID, targetUserID string, perm model.Permission) error
	RevokeFolder(ctx context.Context, callerID, folderID, targetUserID string) error

	// Notes
	CreateNote(ctx context.Context, ownerID, folderID, title, content string) (*model.Note, error)
	GetNote(ctx context.Context, callerID, callerRole, noteID string) (*model.Note, error)
	UpdateNote(ctx context.Context, callerID, noteID, title, content string) (*model.Note, error)
	DeleteNote(ctx context.Context, callerID, noteID string) error
	ShareNote(ctx context.Context, callerID, noteID, targetUserID string, perm model.Permission) error
	RevokeNote(ctx context.Context, callerID, noteID, targetUserID string) error
	ListNotesByFolder(ctx context.Context, callerID, callerRole, folderID string) ([]model.Note, error)
}

type assetService struct {
	folderRepo repository.FolderRepository
	noteRepo   repository.NoteRepository
	permRepo   repository.PermissionRepository
	publisher  *events.Publisher
	rdb        *redis.Client
	teamSvcURL string
	httpClient *http.Client
}

func NewAssetService(
	fr repository.FolderRepository,
	nr repository.NoteRepository,
	pr repository.PermissionRepository,
	pub *events.Publisher,
	rdb *redis.Client,
	teamSvcURL string,
) AssetService {
	return &assetService{
		folderRepo: fr,
		noteRepo:   nr,
		permRepo:   pr,
		publisher:  pub,
		rdb:        rdb,
		teamSvcURL: teamSvcURL,
		httpClient: &http.Client{Timeout: 3 * time.Second},
	}
}

// ─── Folders ──────────────────────────────────────────────────────────────────

func (s *assetService) CreateFolder(ctx context.Context, ownerID, name string) (*model.Folder, error) {
	folder := &model.Folder{ID: uuid.New().String(), Name: name, OwnerID: ownerID}
	if err := s.folderRepo.Create(folder); err != nil {
		return nil, err
	}
	s.emit(ctx, events.ExchangeAssetChanges, events.EvtFolderCreated, map[string]string{
		"folder_id": folder.ID, "owner_id": ownerID,
	})
	return folder, nil
}

func (s *assetService) GetFolder(ctx context.Context, callerID, callerRole, folderID string) (*model.Folder, error) {
	folder, err := s.folderRepo.FindByID(folderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if err := s.assertReadAccess(ctx, callerID, callerRole, model.AssetTypeFolder, folder.ID, folder.OwnerID); err != nil {
		return nil, err
	}
	return folder, nil
}

func (s *assetService) ListFolders(ctx context.Context, callerID string) ([]model.Folder, error) {
	return s.folderRepo.FindByOwner(callerID)
}

func (s *assetService) UpdateFolder(ctx context.Context, callerID, folderID, name string) (*model.Folder, error) {
	folder, err := s.folderRepo.FindByID(folderID)
	if err != nil {
		return nil, ErrNotFound
	}
	if err := s.assertWriteAccess(ctx, callerID, model.AssetTypeFolder, folder.ID, folder.OwnerID); err != nil {
		return nil, err
	}
	folder.Name = name
	if err := s.folderRepo.Update(folder); err != nil {
		return nil, err
	}
	s.emit(ctx, events.ExchangeAssetChanges, events.EvtFolderUpdated, map[string]string{"folder_id": folderID})
	return folder, nil
}

func (s *assetService) DeleteFolder(ctx context.Context, callerID, folderID string) error {
	folder, err := s.folderRepo.FindByID(folderID)
	if err != nil {
		return ErrNotFound
	}
	if folder.OwnerID != callerID {
		return ErrForbidden
	}
	// Cascade: delete notes and permissions
	if err := s.noteRepo.DeleteByFolder(folderID); err != nil {
		return err
	}
	if err := s.permRepo.DeleteByAsset(model.AssetTypeFolder, folderID); err != nil {
		return err
	}
	if err := s.folderRepo.Delete(folderID); err != nil {
		return err
	}
	s.emit(ctx, events.ExchangeAssetChanges, events.EvtFolderDeleted, map[string]string{"folder_id": folderID})
	return nil
}

// ShareFolder grants permission to targetUserID and propagates to all notes in the folder.
func (s *assetService) ShareFolder(ctx context.Context, callerID, folderID, targetUserID string, perm model.Permission) error {
	folder, err := s.folderRepo.FindByID(folderID)
	if err != nil {
		return ErrNotFound
	}
	if err := s.assertWriteAccess(ctx, callerID, model.AssetTypeFolder, folder.ID, folder.OwnerID); err != nil {
		return err
	}

	if err := s.permRepo.Upsert(&model.AssetPermission{
		AssetType: model.AssetTypeFolder, AssetID: folderID, UserID: targetUserID, Permission: perm,
	}); err != nil {
		return err
	}
	s.invalidateACLCache(ctx, model.AssetTypeFolder, folderID, targetUserID)

	// Inherit: share all notes within the folder
	notes, _ := s.noteRepo.FindByFolder(folderID)
	for _, n := range notes {
		_ = s.permRepo.Upsert(&model.AssetPermission{
			AssetType: model.AssetTypeNote, AssetID: n.ID, UserID: targetUserID, Permission: perm,
		})
		s.invalidateACLCache(ctx, model.AssetTypeNote, n.ID, targetUserID)
	}

	s.emit(ctx, events.ExchangeAssetChanges, events.EvtFolderShared, map[string]string{
		"folder_id": folderID, "shared_with": targetUserID, "permission": string(perm),
	})
	return nil
}

func (s *assetService) RevokeFolder(ctx context.Context, callerID, folderID, targetUserID string) error {
	folder, err := s.folderRepo.FindByID(folderID)
	if err != nil {
		return ErrNotFound
	}
	if err := s.assertWriteAccess(ctx, callerID, model.AssetTypeFolder, folder.ID, folder.OwnerID); err != nil {
		return err
	}
	_ = s.permRepo.Delete(model.AssetTypeFolder, folderID, targetUserID)
	s.invalidateACLCache(ctx, model.AssetTypeFolder, folderID, targetUserID)

	notes, _ := s.noteRepo.FindByFolder(folderID)
	for _, n := range notes {
		_ = s.permRepo.Delete(model.AssetTypeNote, n.ID, targetUserID)
		s.invalidateACLCache(ctx, model.AssetTypeNote, n.ID, targetUserID)
	}
	s.emit(ctx, events.ExchangeAssetChanges, events.EvtAccessRevoked, map[string]string{
		"asset_type": string(model.AssetTypeFolder), "asset_id": folderID, "user_id": targetUserID,
	})
	return nil
}

// ─── Notes ────────────────────────────────────────────────────────────────────

func (s *assetService) CreateNote(ctx context.Context, ownerID, folderID, title, content string) (*model.Note, error) {
	// Validate folder exists and caller owns it or has write access
	folder, err := s.folderRepo.FindByID(folderID)
	if err != nil {
		return nil, ErrNotFound
	}
	if err := s.assertWriteAccess(ctx, ownerID, model.AssetTypeFolder, folder.ID, folder.OwnerID); err != nil {
		return nil, err
	}
	note := &model.Note{ID: uuid.New().String(), Title: title, Content: content, FolderID: folderID, OwnerID: ownerID}
	if err := s.noteRepo.Create(note); err != nil {
		return nil, err
	}
	s.emit(ctx, events.ExchangeAssetChanges, events.EvtNoteCreated, map[string]string{"note_id": note.ID})
	return note, nil
}

func (s *assetService) GetNote(ctx context.Context, callerID, callerRole, noteID string) (*model.Note, error) {
	note, err := s.noteRepo.FindByID(noteID)
	if err != nil {
		return nil, ErrNotFound
	}
	if err := s.assertReadAccess(ctx, callerID, callerRole, model.AssetTypeNote, note.ID, note.OwnerID); err != nil {
		return nil, err
	}
	return note, nil
}

func (s *assetService) UpdateNote(ctx context.Context, callerID, noteID, title, content string) (*model.Note, error) {
	note, err := s.noteRepo.FindByID(noteID)
	if err != nil {
		return nil, ErrNotFound
	}
	if err := s.assertWriteAccess(ctx, callerID, model.AssetTypeNote, note.ID, note.OwnerID); err != nil {
		return nil, err
	}
	note.Title = title
	note.Content = content
	if err := s.noteRepo.Update(note); err != nil {
		return nil, err
	}
	s.invalidateMetadataCache(ctx, model.AssetTypeNote, noteID)
	s.emit(ctx, events.ExchangeAssetChanges, events.EvtNoteUpdated, map[string]string{"note_id": noteID})
	return note, nil
}

func (s *assetService) DeleteNote(ctx context.Context, callerID, noteID string) error {
	note, err := s.noteRepo.FindByID(noteID)
	if err != nil {
		return ErrNotFound
	}
	if note.OwnerID != callerID {
		return ErrForbidden
	}
	_ = s.permRepo.DeleteByAsset(model.AssetTypeNote, noteID)
	if err := s.noteRepo.Delete(noteID); err != nil {
		return err
	}
	s.emit(ctx, events.ExchangeAssetChanges, events.EvtNoteDeleted, map[string]string{"note_id": noteID})
	return nil
}

func (s *assetService) ShareNote(ctx context.Context, callerID, noteID, targetUserID string, perm model.Permission) error {
	note, err := s.noteRepo.FindByID(noteID)
	if err != nil {
		return ErrNotFound
	}
	if err := s.assertWriteAccess(ctx, callerID, model.AssetTypeNote, note.ID, note.OwnerID); err != nil {
		return err
	}
	if err := s.permRepo.Upsert(&model.AssetPermission{
		AssetType: model.AssetTypeNote, AssetID: noteID, UserID: targetUserID, Permission: perm,
	}); err != nil {
		return err
	}
	s.invalidateACLCache(ctx, model.AssetTypeNote, noteID, targetUserID)
	s.emit(ctx, events.ExchangeAssetChanges, events.EvtNoteShared, map[string]string{
		"note_id": noteID, "shared_with": targetUserID, "permission": string(perm),
	})
	return nil
}

func (s *assetService) RevokeNote(ctx context.Context, callerID, noteID, targetUserID string) error {
	note, err := s.noteRepo.FindByID(noteID)
	if err != nil {
		return ErrNotFound
	}
	if err := s.assertWriteAccess(ctx, callerID, model.AssetTypeNote, note.ID, note.OwnerID); err != nil {
		return err
	}
	_ = s.permRepo.Delete(model.AssetTypeNote, noteID, targetUserID)
	s.invalidateACLCache(ctx, model.AssetTypeNote, noteID, targetUserID)
	return nil
}

func (s *assetService) ListNotesByFolder(ctx context.Context, callerID, callerRole, folderID string) ([]model.Note, error) {
	folder, err := s.folderRepo.FindByID(folderID)
	if err != nil {
		return nil, ErrNotFound
	}
	if err := s.assertReadAccess(ctx, callerID, callerRole, model.AssetTypeFolder, folder.ID, folder.OwnerID); err != nil {
		return nil, err
	}
	return s.noteRepo.FindByFolder(folderID)
}

// ─── Access Control ───────────────────────────────────────────────────────────

type cachedACL struct {
	Permission string `json:"permission"` // "read", "write", or "owner"
}

func (s *assetService) assertReadAccess(ctx context.Context, callerID, callerRole string, assetType model.AssetType, assetID, ownerID string) error {
	if callerID == ownerID {
		return nil
	}

	// Check Redis ACL cache first
	if cached, ok := s.getACLCache(ctx, assetType, assetID, callerID); ok {
		if cached.Permission != "" {
			return nil
		}
	}

	// Check explicit permissions in DB
	perm, err := s.permRepo.Find(assetType, assetID, callerID)
	if err == nil {
		s.setACLCache(ctx, assetType, assetID, callerID, cachedACL{Permission: string(perm.Permission)})
		return nil
	}

	// Managers have implicit read access to their team members' assets
	if callerRole == "manager" {
		isManager, err := s.isManagerOf(callerID, ownerID)
		if err == nil && isManager {
			s.setACLCache(ctx, assetType, assetID, callerID, cachedACL{Permission: "read"})
			return nil
		}
	}

	return ErrForbidden
}

func (s *assetService) assertWriteAccess(ctx context.Context, callerID string, assetType model.AssetType, assetID, ownerID string) error {
	if callerID == ownerID {
		return nil
	}

	if cached, ok := s.getACLCache(ctx, assetType, assetID, callerID); ok {
		if cached.Permission == "write" {
			return nil
		}
		return ErrForbidden
	}

	perm, err := s.permRepo.Find(assetType, assetID, callerID)
	if err != nil || perm.Permission != model.PermWrite {
		return ErrForbidden
	}
	s.setACLCache(ctx, assetType, assetID, callerID, cachedACL{Permission: "write"})
	return nil
}

// isManagerOf calls the team-service to check if managerID manages memberID.
func (s *assetService) isManagerOf(managerID, memberID string) (bool, error) {
	url := fmt.Sprintf("%s/internal/teams/manager-check?manager=%s&member=%s", s.teamSvcURL, managerID, memberID)
	resp, err := s.httpClient.Get(url)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	var body struct {
		Data struct {
			IsManager bool `json:"is_manager"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return false, err
	}
	return body.Data.IsManager, nil
}

// ─── Redis helpers ────────────────────────────────────────────────────────────

func aclKey(assetType model.AssetType, assetID, userID string) string {
	return fmt.Sprintf("asset:%s:%s:acl:%s", assetType, assetID, userID)
}

func metaKey(assetType model.AssetType, assetID string) string {
	return fmt.Sprintf("asset:%s:%s:meta", assetType, assetID)
}

func (s *assetService) getACLCache(ctx context.Context, assetType model.AssetType, assetID, userID string) (cachedACL, bool) {
	val, err := s.rdb.Get(ctx, aclKey(assetType, assetID, userID)).Bytes()
	if err != nil {
		return cachedACL{}, false
	}
	var a cachedACL
	if err := json.Unmarshal(val, &a); err != nil {
		return cachedACL{}, false
	}
	return a, true
}

func (s *assetService) setACLCache(ctx context.Context, assetType model.AssetType, assetID, userID string, a cachedACL) {
	b, _ := json.Marshal(a)
	_ = s.rdb.Set(ctx, aclKey(assetType, assetID, userID), b, aclCacheTTL).Err()
}

func (s *assetService) invalidateACLCache(ctx context.Context, assetType model.AssetType, assetID, userID string) {
	_ = s.rdb.Del(ctx, aclKey(assetType, assetID, userID)).Err()
}

func (s *assetService) invalidateMetadataCache(ctx context.Context, assetType model.AssetType, assetID string) {
	_ = s.rdb.Del(ctx, metaKey(assetType, assetID)).Err()
}

func (s *assetService) emit(ctx context.Context, exchange, evtType string, payload interface{}) {
	if s.publisher != nil {
		_ = s.publisher.Publish(ctx, exchange, evtType, payload)
	}
}
