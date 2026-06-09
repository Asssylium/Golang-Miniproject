package models

import (
	"time"
)

// Team represents a team in the system
type Team struct {
	TeamID    string    `json:"team_id" db:"team_id"`
	TeamName  string    `json:"team_name" db:"team_name"`
	CreatedBy string    `json:"created_by" db:"created_by"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// TeamManager represents a manager in a team
type TeamManager struct {
	TeamID    string    `json:"team_id" db:"team_id"`
	UserID    string    `json:"user_id" db:"user_id"`
	IsPrimary bool      `json:"is_primary" db:"is_primary"`
	AddedAt   time.Time `json:"added_at" db:"added_at"`
}

// TeamMember represents a member in a team
type TeamMember struct {
	TeamID  string    `json:"team_id" db:"team_id"`
	UserID  string    `json:"user_id" db:"user_id"`
	AddedAt time.Time `json:"added_at" db:"added_at"`
	AddedBy string    `json:"added_by" db:"added_by"`
}

// CreateTeamRequest represents a team creation request
type CreateTeamRequest struct {
	TeamName string `json:"team_name"`
}

// TeamResponse represents a team with its managers and members
type TeamResponse struct {
	Team     Team                  `json:"team"`
	Managers []TeamManagerResponse `json:"managers"`
	Members  []TeamMemberResponse  `json:"members"`
}

// TeamManagerResponse represents a manager with user details
type TeamManagerResponse struct {
	UserID    string    `json:"user_id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	IsPrimary bool      `json:"is_primary"`
	AddedAt   time.Time `json:"added_at"`
}

// TeamMemberResponse represents a member with user details
type TeamMemberResponse struct {
	UserID   string    `json:"user_id"`
	Username string    `json:"username"`
	Email    string    `json:"email"`
	AddedAt  time.Time `json:"added_at"`
	AddedBy  string    `json:"added_by"`
}

// AddManagerRequest represents a request to add a manager
type AddManagerRequest struct {
	UserID string `json:"user_id"`
}

// AddMemberRequest represents a request to add a member
type AddMemberRequest struct {
	UserID string `json:"user_id"`
}

// UserInfo represents basic user information (from Auth Service)
type UserInfo struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Role     string `json:"role"`
}
