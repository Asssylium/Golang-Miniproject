package model

import (
	"encoding/json"
	"time"
)

// AuditLog is a persisted record of every domain event received from RabbitMQ.
type AuditLog struct {
	ID        uint            `gorm:"primaryKey;autoIncrement" json:"id"`
	Exchange  string          `gorm:"not null" json:"exchange"`
	EventType string          `gorm:"not null;index" json:"event_type"`
	Payload   json.RawMessage `gorm:"type:jsonb" json:"payload"`
	CreatedAt time.Time       `json:"occurred_at"`
}
