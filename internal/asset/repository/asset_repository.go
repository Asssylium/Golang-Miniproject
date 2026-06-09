package repository

import (
	"database/sql"
	"fmt"

	"github.com/Asssylium/golang-capstone/internal/asset/models"
	"github.com/Asssylium/golang-capstone/pkg/database"
)

// AssetRepository handles asset database operations
type AssetRepository struct {
	db *database.DB
}

// NewAssetRepository creates a new asset repository
func NewAssetRepository(db *database.DB) *AssetRepository {
	return &AssetRepository{db: db}
}

// --- Folder Operations ---

// CreateFolder creates a new folder
func (r *AssetRepository) CreateFolder(folder *models.Folder) error {
	query := `
		INSERT INTO folders (folder_name, owner_id, parent_folder_id)
		VALUES ($1, $2, $3)
		RETURNING folder_id, created_at, updated_at
	`

	err := r.db.QueryRow(query, folder.FolderName, folder.OwnerID, folder.ParentFolderID).Scan(
		&folder.FolderID,
		&folder.CreatedAt,
		&folder.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create folder: %w", err)
	}

	return nil
}

// GetFolderByID retrieves a folder by ID
func (r *AssetRepository) GetFolderByID(folderID string) (*models.Folder, error) {
	query := `
		SELECT folder_id, folder_name, owner_id, parent_folder_id, created_at, updated_at
		FROM folders
		WHERE folder_id = $1
	`

	folder := &models.Folder{}
	err := r.db.QueryRow(query, folderID).Scan(
		&folder.FolderID,
		&folder.FolderName,
		&folder.OwnerID,
		&folder.ParentFolderID,
		&folder.CreatedAt,
		&folder.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get folder: %w", err)
	}

	return folder, nil
}

// GetFoldersByOwner retrieves all folders owned by a user
func (r *AssetRepository) GetFoldersByOwner(ownerID string) ([]*models.Folder, error) {
	query := `
		SELECT folder_id, folder_name, owner_id, parent_folder_id, created_at, updated_at
		FROM folders
		WHERE owner_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(query, ownerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get folders: %w", err)
	}
	defer rows.Close()

	folders := make([]*models.Folder, 0)
	for rows.Next() {
		folder := &models.Folder{}
		err := rows.Scan(&folder.FolderID, &folder.FolderName, &folder.OwnerID, &folder.ParentFolderID, &folder.CreatedAt, &folder.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan folder: %w", err)
		}
		folders = append(folders, folder)
	}

	return folders, nil
}

// UpdateFolder updates a folder
func (r *AssetRepository) UpdateFolder(folder *models.Folder) error {
	query := `
		UPDATE folders
		SET folder_name = $1, updated_at = NOW()
		WHERE folder_id = $2
	`

	_, err := r.db.Exec(query, folder.FolderName, folder.FolderID)
	if err != nil {
		return fmt.Errorf("failed to update folder: %w", err)
	}

	return nil
}

// DeleteFolder deletes a folder
func (r *AssetRepository) DeleteFolder(folderID string) error {
	query := `DELETE FROM folders WHERE folder_id = $1`
	_, err := r.db.Exec(query, folderID)
	if err != nil {
		return fmt.Errorf("failed to delete folder: %w", err)
	}
	return nil
}

// --- Note Operations ---

// CreateNote creates a new note
func (r *AssetRepository) CreateNote(note *models.Note) error {
	query := `
		INSERT INTO notes (note_name, content, folder_id, owner_id)
		VALUES ($1, $2, $3, $4)
		RETURNING note_id, created_at, updated_at
	`

	err := r.db.QueryRow(query, note.NoteName, note.Content, note.FolderID, note.OwnerID).Scan(
		&note.NoteID,
		&note.CreatedAt,
		&note.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create note: %w", err)
	}

	return nil
}

// GetNoteByID retrieves a note by ID
func (r *AssetRepository) GetNoteByID(noteID string) (*models.Note, error) {
	query := `
		SELECT note_id, note_name, content, folder_id, owner_id, created_at, updated_at
		FROM notes
		WHERE note_id = $1
	`

	note := &models.Note{}
	err := r.db.QueryRow(query, noteID).Scan(
		&note.NoteID,
		&note.NoteName,
		&note.Content,
		&note.FolderID,
		&note.OwnerID,
		&note.CreatedAt,
		&note.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get note: %w", err)
	}

	return note, nil
}

// GetNotesByFolder retrieves all notes in a folder
func (r *AssetRepository) GetNotesByFolder(folderID string) ([]*models.Note, error) {
	query := `
		SELECT note_id, note_name, content, folder_id, owner_id, created_at, updated_at
		FROM notes
		WHERE folder_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(query, folderID)
	if err != nil {
		return nil, fmt.Errorf("failed to get notes: %w", err)
	}
	defer rows.Close()

	notes := make([]*models.Note, 0)
	for rows.Next() {
		note := &models.Note{}
		err := rows.Scan(&note.NoteID, &note.NoteName, &note.Content, &note.FolderID, &note.OwnerID, &note.CreatedAt, &note.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan note: %w", err)
		}
		notes = append(notes, note)
	}

	return notes, nil
}

// UpdateNote updates a note
func (r *AssetRepository) UpdateNote(note *models.Note) error {
	query := `
		UPDATE notes
		SET note_name = $1, content = $2, updated_at = NOW()
		WHERE note_id = $3
	`

	_, err := r.db.Exec(query, note.NoteName, note.Content, note.NoteID)
	if err != nil {
		return fmt.Errorf("failed to update note: %w", err)
	}

	return nil
}

// DeleteNote deletes a note
func (r *AssetRepository) DeleteNote(noteID string) error {
	query := `DELETE FROM notes WHERE note_id = $1`
	_, err := r.db.Exec(query, noteID)
	if err != nil {
		return fmt.Errorf("failed to delete note: %w", err)
	}
	return nil
}

// --- Permission Operations ---

// GrantPermission grants a permission
func (r *AssetRepository) GrantPermission(permission *models.Permission) error {
	query := `
		INSERT INTO permissions (resource_type, resource_id, granted_to_user_id, granted_by_user_id, permission_level)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING permission_id, created_at
	`

	err := r.db.QueryRow(
		query,
		permission.ResourceType,
		permission.ResourceID,
		permission.GrantedToUserID,
		permission.GrantedByUserID,
		permission.PermissionLevel,
	).Scan(&permission.PermissionID, &permission.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to grant permission: %w", err)
	}

	return nil
}

// RevokePermission revokes a permission
func (r *AssetRepository) RevokePermission(permissionID string) error {
	query := `DELETE FROM permissions WHERE permission_id = $1`
	_, err := r.db.Exec(query, permissionID)
	if err != nil {
		return fmt.Errorf("failed to revoke permission: %w", err)
	}
	return nil
}

// GetPermission retrieves a permission by ID
func (r *AssetRepository) GetPermission(permissionID string) (*models.Permission, error) {
	query := `
		SELECT permission_id, resource_type, resource_id, granted_to_user_id, granted_by_user_id, permission_level, created_at
		FROM permissions
		WHERE permission_id = $1
	`

	permission := &models.Permission{}
	err := r.db.QueryRow(query, permissionID).Scan(
		&permission.PermissionID,
		&permission.ResourceType,
		&permission.ResourceID,
		&permission.GrantedToUserID,
		&permission.GrantedByUserID,
		&permission.PermissionLevel,
		&permission.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get permission: %w", err)
	}

	return permission, nil
}

// GetUserPermission checks if user has permission on a resource
func (r *AssetRepository) GetUserPermission(resourceType, resourceID, userID string) (*models.Permission, error) {
	query := `
		SELECT permission_id, resource_type, resource_id, granted_to_user_id, granted_by_user_id, permission_level, created_at
		FROM permissions
		WHERE resource_type = $1 AND resource_id = $2 AND granted_to_user_id = $3
	`

	permission := &models.Permission{}
	err := r.db.QueryRow(query, resourceType, resourceID, userID).Scan(
		&permission.PermissionID,
		&permission.ResourceType,
		&permission.ResourceID,
		&permission.GrantedToUserID,
		&permission.GrantedByUserID,
		&permission.PermissionLevel,
		&permission.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get user permission: %w", err)
	}

	return permission, nil
}

// GetResourcePermissions retrieves all permissions for a resource
func (r *AssetRepository) GetResourcePermissions(resourceType, resourceID string) ([]*models.Permission, error) {
	query := `
		SELECT permission_id, resource_type, resource_id, granted_to_user_id, granted_by_user_id, permission_level, created_at
		FROM permissions
		WHERE resource_type = $1 AND resource_id = $2
	`

	rows, err := r.db.Query(query, resourceType, resourceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get permissions: %w", err)
	}
	defer rows.Close()

	permissions := make([]*models.Permission, 0)
	for rows.Next() {
		permission := &models.Permission{}
		err := rows.Scan(
			&permission.PermissionID,
			&permission.ResourceType,
			&permission.ResourceID,
			&permission.GrantedToUserID,
			&permission.GrantedByUserID,
			&permission.PermissionLevel,
			&permission.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan permission: %w", err)
		}
		permissions = append(permissions, permission)
	}

	return permissions, nil
}

// GetSharedWithUser retrieves all resources shared with a user
func (r *AssetRepository) GetSharedWithUser(userID string) ([]*models.SharedResource, error) {
	query := `
		SELECT 
			p.resource_type,
			p.resource_id,
			CASE 
				WHEN p.resource_type = 'folder' THEN f.folder_name
				WHEN p.resource_type = 'note' THEN n.note_name
			END as resource_name,
			CASE 
				WHEN p.resource_type = 'folder' THEN f.owner_id
				WHEN p.resource_type = 'note' THEN n.owner_id
			END as owner_id,
			p.permission_level,
			p.granted_by_user_id,
			p.created_at
		FROM permissions p
		LEFT JOIN folders f ON p.resource_type = 'folder' AND p.resource_id = f.folder_id
		LEFT JOIN notes n ON p.resource_type = 'note' AND p.resource_id = n.note_id
		WHERE p.granted_to_user_id = $1
		ORDER BY p.created_at DESC
	`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get shared resources: %w", err)
	}
	defer rows.Close()

	resources := make([]*models.SharedResource, 0)
	for rows.Next() {
		resource := &models.SharedResource{}
		err := rows.Scan(
			&resource.ResourceType,
			&resource.ResourceID,
			&resource.ResourceName,
			&resource.OwnerID,
			&resource.PermissionLevel,
			&resource.GrantedBy,
			&resource.SharedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan shared resource: %w", err)
		}
		resources = append(resources, resource)
	}

	return resources, nil
}

// RevokeAllPermissionsForResource revokes all permissions for a resource (when deleting)
func (r *AssetRepository) RevokeAllPermissionsForResource(resourceType, resourceID string) error {
	query := `DELETE FROM permissions WHERE resource_type = $1 AND resource_id = $2`
	_, err := r.db.Exec(query, resourceType, resourceID)
	if err != nil {
		return fmt.Errorf("failed to revoke all permissions: %w", err)
	}
	return nil
}
