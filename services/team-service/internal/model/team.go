package model

import "time"

// Team is the aggregate root.
type Team struct {
	ID        string       `gorm:"primaryKey;type:uuid" json:"id"`
	Name      string       `gorm:"not null" json:"name"`
	Members   []TeamMember `gorm:"foreignKey:TeamID" json:"members,omitempty"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
}

// TeamMemberRole distinguishes the level of authority within a team.
type TeamMemberRole string

const (
	RolePrimaryManager TeamMemberRole = "primary_manager"
	RoleManager        TeamMemberRole = "manager"
	RoleMember         TeamMemberRole = "member"
)

// TeamMember is the join table that stores user–team relationships.
type TeamMember struct {
	ID        uint           `gorm:"primaryKey;autoIncrement" json:"-"`
	TeamID    string         `gorm:"type:uuid;not null;index" json:"team_id"`
	UserID    string         `gorm:"type:uuid;not null" json:"user_id"`
	Role      TeamMemberRole `gorm:"type:varchar(20);not null" json:"role"`
	CreatedAt time.Time      `json:"joined_at"`
}

// ─── DTOs ────────────────────────────────────────────────────────────────────

type CreateTeamRequest struct {
	Name string `json:"name" binding:"required,min=2,max=100"`
}

type AddMemberRequest struct {
	UserID string `json:"user_id" binding:"required"`
}

type AddManagerRequest struct {
	UserID string `json:"user_id" binding:"required"`
}

type TeamResponse struct {
	ID        string               `json:"id"`
	Name      string               `json:"name"`
	Members   []TeamMemberResponse `json:"members"`
	CreatedAt time.Time            `json:"created_at"`
}

type TeamMemberResponse struct {
	UserID string         `json:"user_id"`
	Role   TeamMemberRole `json:"role"`
}
