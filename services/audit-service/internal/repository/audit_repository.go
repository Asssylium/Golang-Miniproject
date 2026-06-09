package repository

import (
	"capstone/audit-service/internal/model"
	"gorm.io/gorm"
)

type AuditRepository interface {
	Save(log *model.AuditLog) error
	FindAll(page, limit int) ([]model.AuditLog, int64, error)
	FindByEventType(eventType string, page, limit int) ([]model.AuditLog, int64, error)
}

type auditRepository struct{ db *gorm.DB }

func NewAuditRepository(db *gorm.DB) AuditRepository { return &auditRepository{db: db} }

func (r *auditRepository) Save(log *model.AuditLog) error {
	return r.db.Create(log).Error
}

func (r *auditRepository) FindAll(page, limit int) ([]model.AuditLog, int64, error) {
	var logs []model.AuditLog
	var total int64
	offset := (page - 1) * limit
	r.db.Model(&model.AuditLog{}).Count(&total)
	err := r.db.Order("created_at desc").Offset(offset).Limit(limit).Find(&logs).Error
	return logs, total, err
}

func (r *auditRepository) FindByEventType(eventType string, page, limit int) ([]model.AuditLog, int64, error) {
	var logs []model.AuditLog
	var total int64
	offset := (page - 1) * limit
	r.db.Model(&model.AuditLog{}).Where("event_type = ?", eventType).Count(&total)
	err := r.db.Where("event_type = ?", eventType).Order("created_at desc").Offset(offset).Limit(limit).Find(&logs).Error
	return logs, total, err
}
