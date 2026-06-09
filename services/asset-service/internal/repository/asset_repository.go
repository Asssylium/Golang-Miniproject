package repository

import (
	"capstone/asset-service/internal/model"

	"gorm.io/gorm"
)

// ─── Folder Repository ────────────────────────────────────────────────────────

type FolderRepository interface {
	Create(f *model.Folder) error
	FindByID(id string) (*model.Folder, error)
	FindByOwner(ownerID string) ([]model.Folder, error)
	Update(f *model.Folder) error
	Delete(id string) error
}

type folderRepo struct{ db *gorm.DB }

func NewFolderRepository(db *gorm.DB) FolderRepository { return &folderRepo{db: db} }

func (r *folderRepo) Create(f *model.Folder) error { return r.db.Create(f).Error }
func (r *folderRepo) FindByID(id string) (*model.Folder, error) {
	var f model.Folder
	err := r.db.Preload("Notes").Where("id = ?", id).First(&f).Error
	return &f, err
}
func (r *folderRepo) FindByOwner(ownerID string) ([]model.Folder, error) {
	var folders []model.Folder
	err := r.db.Where("owner_id = ?", ownerID).Find(&folders).Error
	return folders, err
}
func (r *folderRepo) Update(f *model.Folder) error {
	return r.db.Save(f).Error
}
func (r *folderRepo) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&model.Folder{}).Error
}

// ─── Note Repository ──────────────────────────────────────────────────────────

type NoteRepository interface {
	Create(n *model.Note) error
	FindByID(id string) (*model.Note, error)
	FindByFolder(folderID string) ([]model.Note, error)
	Update(n *model.Note) error
	Delete(id string) error
	DeleteByFolder(folderID string) error
}

type noteRepo struct{ db *gorm.DB }

func NewNoteRepository(db *gorm.DB) NoteRepository { return &noteRepo{db: db} }

func (r *noteRepo) Create(n *model.Note) error { return r.db.Create(n).Error }
func (r *noteRepo) FindByID(id string) (*model.Note, error) {
	var n model.Note
	err := r.db.Where("id = ?", id).First(&n).Error
	return &n, err
}
func (r *noteRepo) FindByFolder(folderID string) ([]model.Note, error) {
	var notes []model.Note
	err := r.db.Where("folder_id = ?", folderID).Find(&notes).Error
	return notes, err
}
func (r *noteRepo) Update(n *model.Note) error  { return r.db.Save(n).Error }
func (r *noteRepo) Delete(id string) error      { return r.db.Where("id = ?", id).Delete(&model.Note{}).Error }
func (r *noteRepo) DeleteByFolder(fid string) error {
	return r.db.Where("folder_id = ?", fid).Delete(&model.Note{}).Error
}

// ─── Permission Repository ────────────────────────────────────────────────────

type PermissionRepository interface {
	Upsert(p *model.AssetPermission) error
	Find(assetType model.AssetType, assetID, userID string) (*model.AssetPermission, error)
	ListByAsset(assetType model.AssetType, assetID string) ([]model.AssetPermission, error)
	Delete(assetType model.AssetType, assetID, userID string) error
	DeleteByAsset(assetType model.AssetType, assetID string) error
	BulkUpsert(perms []model.AssetPermission) error
}

type permRepo struct{ db *gorm.DB }

func NewPermissionRepository(db *gorm.DB) PermissionRepository { return &permRepo{db: db} }

func (r *permRepo) Upsert(p *model.AssetPermission) error {
	var existing model.AssetPermission
	err := r.db.Where("asset_type = ? AND asset_id = ? AND user_id = ?", p.AssetType, p.AssetID, p.UserID).First(&existing).Error
	if err != nil {
		// Not found — create
		return r.db.Create(p).Error
	}
	existing.Permission = p.Permission
	return r.db.Save(&existing).Error
}

func (r *permRepo) Find(assetType model.AssetType, assetID, userID string) (*model.AssetPermission, error) {
	var p model.AssetPermission
	err := r.db.Where("asset_type = ? AND asset_id = ? AND user_id = ?", assetType, assetID, userID).First(&p).Error
	return &p, err
}

func (r *permRepo) ListByAsset(assetType model.AssetType, assetID string) ([]model.AssetPermission, error) {
	var perms []model.AssetPermission
	err := r.db.Where("asset_type = ? AND asset_id = ?", assetType, assetID).Find(&perms).Error
	return perms, err
}

func (r *permRepo) Delete(assetType model.AssetType, assetID, userID string) error {
	return r.db.Where("asset_type = ? AND asset_id = ? AND user_id = ?", assetType, assetID, userID).Delete(&model.AssetPermission{}).Error
}

func (r *permRepo) DeleteByAsset(assetType model.AssetType, assetID string) error {
	return r.db.Where("asset_type = ? AND asset_id = ?", assetType, assetID).Delete(&model.AssetPermission{}).Error
}

func (r *permRepo) BulkUpsert(perms []model.AssetPermission) error {
	for i := range perms {
		if err := r.Upsert(&perms[i]); err != nil {
			return err
		}
	}
	return nil
}
