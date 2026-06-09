package model

import "time"

// ─── Asset types ──────────────────────────────────────────────────────────────

type AssetType string

const (
	AssetTypeFolder AssetType = "folder"
	AssetTypeNote   AssetType = "note"
)

// ─── Permission ───────────────────────────────────────────────────────────────

type Permission string

const (
	PermRead  Permission = "read"
	PermWrite Permission = "write"
)

// ─── Folder ───────────────────────────────────────────────────────────────────

type Folder struct {
	ID        string    `gorm:"primaryKey;type:uuid" json:"id"`
	Name      string    `gorm:"not null" json:"name"`
	OwnerID   string    `gorm:"type:uuid;not null;index" json:"owner_id"`
	Notes     []Note    `gorm:"foreignKey:FolderID" json:"notes,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ─── Note ─────────────────────────────────────────────────────────────────────

type Note struct {
	ID        string    `gorm:"primaryKey;type:uuid" json:"id"`
	Title     string    `gorm:"not null" json:"title"`
	Content   string    `gorm:"type:text" json:"content"`
	FolderID  string    `gorm:"type:uuid;not null;index" json:"folder_id"`
	OwnerID   string    `gorm:"type:uuid;not null;index" json:"owner_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ─── AssetPermission (ACL) ────────────────────────────────────────────────────

type AssetPermission struct {
	ID         uint       `gorm:"primaryKey;autoIncrement" json:"-"`
	AssetType  AssetType  `gorm:"type:varchar(10);not null" json:"asset_type"`
	AssetID    string     `gorm:"type:uuid;not null;index" json:"asset_id"`
	UserID     string     `gorm:"type:uuid;not null" json:"user_id"`
	Permission Permission `gorm:"type:varchar(5);not null" json:"permission"`
	CreatedAt  time.Time  `json:"granted_at"`
}

// ─── DTOs ─────────────────────────────────────────────────────────────────────

type CreateFolderRequest struct {
	Name string `json:"name" binding:"required,min=1,max=200"`
}

type UpdateFolderRequest struct {
	Name string `json:"name" binding:"required,min=1,max=200"`
}

type CreateNoteRequest struct {
	Title   string `json:"title" binding:"required,min=1,max=300"`
	Content string `json:"content"`
}

type UpdateNoteRequest struct {
	Title   string `json:"title" binding:"required,min=1,max=300"`
	Content string `json:"content"`
}

type ShareRequest struct {
	UserID     string     `json:"user_id" binding:"required"`
	Permission Permission `json:"permission" binding:"required,oneof=read write"`
}
