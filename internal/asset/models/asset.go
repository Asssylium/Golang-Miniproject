package models

import (
	"time"
)

// Folder represents a folder in the system
type Folder struct {
	FolderID       string    `json:"folder_id" db:"folder_id"`
	FolderName     string    `json:"folder_name" db:"folder_name"`
	OwnerID        string    `json:"owner_id" db:"owner_id"`
	ParentFolderID *string   `json:"parent_folder_id,omitempty" db:"parent_folder_id"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
}

// Note represents a note in the system
type Note struct {
	NoteID    string    `json:"note_id" db:"note_id"`
	NoteName  string    `json:"note_name" db:"note_name"`
	Content   string    `json:"content" db:"content"`
	FolderID  string    `json:"folder_id" db:"folder_id"`
	OwnerID   string    `json:"owner_id" db:"owner_id"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// Permission represents a sharing permission
type Permission struct {
	PermissionID      string    `json:"permission_id" db:"permission_id"`
	ResourceType      string    `json:"resource_type" db:"resource_type"` // "folder" or "note"
	ResourceID        string    `json:"resource_id" db:"resource_id"`
	GrantedToUserID   string    `json:"granted_to_user_id" db:"granted_to_user_id"`
	GrantedByUserID   string    `json:"granted_by_user_id" db:"granted_by_user_id"`
	PermissionLevel   string    `json:"permission_level" db:"permission_level"` // "read" or "write"
	CreatedAt         time.Time `json:"created_at" db:"created_at"`
}

// CreateFolderRequest represents a folder creation request
type CreateFolderRequest struct {
	FolderName     string  `json:"folder_name"`
	ParentFolderID *string `json:"parent_folder_id,omitempty"`
}

// UpdateFolderRequest represents a folder update request
type UpdateFolderRequest struct {
	FolderName string `json:"folder_name"`
}

// CreateNoteRequest represents a note creation request
type CreateNoteRequest struct {
	NoteName string `json:"note_name"`
	Content  string `json:"content"`
	FolderID string `json:"folder_id"`
}

// UpdateNoteRequest represents a note update request
type UpdateNoteRequest struct {
	NoteName string `json:"note_name"`
	Content  string `json:"content"`
}

// ShareResourceRequest represents a sharing request
type ShareResourceRequest struct {
	ResourceType    string `json:"resource_type"` // "folder" or "note"
	ResourceID      string `json:"resource_id"`
	GrantToUserID   string `json:"grant_to_user_id"`
	PermissionLevel string `json:"permission_level"` // "read" or "write"
}

// FolderWithNotes represents a folder with its notes
type FolderWithNotes struct {
	Folder Folder `json:"folder"`
	Notes  []Note `json:"notes"`
}

// SharedResource represents a shared resource with permission details
type SharedResource struct {
	ResourceType    string    `json:"resource_type"`
	ResourceID      string    `json:"resource_id"`
	ResourceName    string    `json:"resource_name"`
	OwnerID         string    `json:"owner_id"`
	PermissionLevel string    `json:"permission_level"`
	GrantedBy       string    `json:"granted_by"`
	SharedAt        time.Time `json:"shared_at"`
}
