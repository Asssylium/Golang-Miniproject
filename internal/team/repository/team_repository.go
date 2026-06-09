package repository

import (
	"database/sql"
	"fmt"

	"github.com/Asssylium/golang-capstone/internal/team/models"
	"github.com/Asssylium/golang-capstone/pkg/database"
)

// TeamRepository handles team database operations
type TeamRepository struct {
	db *database.DB
}

// NewTeamRepository creates a new team repository
func NewTeamRepository(db *database.DB) *TeamRepository {
	return &TeamRepository{db: db}
}

// CreateTeam creates a new team
func (r *TeamRepository) CreateTeam(team *models.Team) error {
	query := `
		INSERT INTO teams (team_name, created_by)
		VALUES ($1, $2)
		RETURNING team_id, created_at, updated_at
	`

	err := r.db.QueryRow(query, team.TeamName, team.CreatedBy).Scan(
		&team.TeamID,
		&team.CreatedAt,
		&team.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create team: %w", err)
	}

	return nil
}

// AddManager adds a manager to a team
func (r *TeamRepository) AddManager(teamID, userID string, isPrimary bool) error {
	query := `
		INSERT INTO team_managers (team_id, user_id, is_primary)
		VALUES ($1, $2, $3)
	`

	_, err := r.db.Exec(query, teamID, userID, isPrimary)
	if err != nil {
		return fmt.Errorf("failed to add manager: %w", err)
	}

	return nil
}

// RemoveManager removes a manager from a team
func (r *TeamRepository) RemoveManager(teamID, userID string) error {
	query := `DELETE FROM team_managers WHERE team_id = $1 AND user_id = $2`
	_, err := r.db.Exec(query, teamID, userID)
	if err != nil {
		return fmt.Errorf("failed to remove manager: %w", err)
	}
	return nil
}

// AddMember adds a member to a team
func (r *TeamRepository) AddMember(teamID, userID, addedBy string) error {
	query := `
		INSERT INTO team_members (team_id, user_id, added_by)
		VALUES ($1, $2, $3)
	`

	_, err := r.db.Exec(query, teamID, userID, addedBy)
	if err != nil {
		return fmt.Errorf("failed to add member: %w", err)
	}

	return nil
}

// RemoveMember removes a member from a team
func (r *TeamRepository) RemoveMember(teamID, userID string) error {
	query := `DELETE FROM team_members WHERE team_id = $1 AND user_id = $2`
	_, err := r.db.Exec(query, teamID, userID)
	if err != nil {
		return fmt.Errorf("failed to remove member: %w", err)
	}
	return nil
}

// GetTeamByID retrieves a team by ID
func (r *TeamRepository) GetTeamByID(teamID string) (*models.Team, error) {
	query := `
		SELECT team_id, team_name, created_by, created_at, updated_at
		FROM teams
		WHERE team_id = $1
	`

	team := &models.Team{}
	err := r.db.QueryRow(query, teamID).Scan(
		&team.TeamID,
		&team.TeamName,
		&team.CreatedBy,
		&team.CreatedAt,
		&team.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get team: %w", err)
	}

	return team, nil
}

// GetTeamManagers retrieves all managers of a team
func (r *TeamRepository) GetTeamManagers(teamID string) ([]*models.TeamManager, error) {
	query := `
		SELECT team_id, user_id, is_primary, added_at
		FROM team_managers
		WHERE team_id = $1
		ORDER BY is_primary DESC, added_at ASC
	`

	rows, err := r.db.Query(query, teamID)
	if err != nil {
		return nil, fmt.Errorf("failed to get managers: %w", err)
	}
	defer rows.Close()

	managers := make([]*models.TeamManager, 0)
	for rows.Next() {
		manager := &models.TeamManager{}
		err := rows.Scan(&manager.TeamID, &manager.UserID, &manager.IsPrimary, &manager.AddedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan manager: %w", err)
		}
		managers = append(managers, manager)
	}

	return managers, nil
}

// GetTeamMembers retrieves all members of a team
func (r *TeamRepository) GetTeamMembers(teamID string) ([]*models.TeamMember, error) {
	query := `
		SELECT team_id, user_id, added_at, added_by
		FROM team_members
		WHERE team_id = $1
		ORDER BY added_at ASC
	`

	rows, err := r.db.Query(query, teamID)
	if err != nil {
		return nil, fmt.Errorf("failed to get members: %w", err)
	}
	defer rows.Close()

	members := make([]*models.TeamMember, 0)
	for rows.Next() {
		member := &models.TeamMember{}
		err := rows.Scan(&member.TeamID, &member.UserID, &member.AddedAt, &member.AddedBy)
		if err != nil {
			return nil, fmt.Errorf("failed to scan member: %w", err)
		}
		members = append(members, member)
	}

	return members, nil
}

// IsManager checks if a user is a manager of a team
func (r *TeamRepository) IsManager(teamID, userID string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM team_managers WHERE team_id = $1 AND user_id = $2)`
	var exists bool
	err := r.db.QueryRow(query, teamID, userID).Scan(&exists)
	return exists, err
}

// IsPrimaryManager checks if a user is the primary manager of a team
func (r *TeamRepository) IsPrimaryManager(teamID, userID string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM team_managers WHERE team_id = $1 AND user_id = $2 AND is_primary = true)`
	var exists bool
	err := r.db.QueryRow(query, teamID, userID).Scan(&exists)
	return exists, err
}

// IsMember checks if a user is a member of a team
func (r *TeamRepository) IsMember(teamID, userID string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM team_members WHERE team_id = $1 AND user_id = $2)`
	var exists bool
	err := r.db.QueryRow(query, teamID, userID).Scan(&exists)
	return exists, err
}

// GetUserTeams retrieves all teams a user is part of (as manager or member)
func (r *TeamRepository) GetUserTeams(userID string) ([]*models.Team, error) {
	query := `
		SELECT DISTINCT t.team_id, t.team_name, t.created_by, t.created_at, t.updated_at
		FROM teams t
		LEFT JOIN team_managers tm ON t.team_id = tm.team_id
		LEFT JOIN team_members tmem ON t.team_id = tmem.team_id
		WHERE tm.user_id = $1 OR tmem.user_id = $1
		ORDER BY t.created_at DESC
	`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user teams: %w", err)
	}
	defer rows.Close()

	teams := make([]*models.Team, 0)
	for rows.Next() {
		team := &models.Team{}
		err := rows.Scan(&team.TeamID, &team.TeamName, &team.CreatedBy, &team.CreatedAt, &team.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan team: %w", err)
		}
		teams = append(teams, team)
	}

	return teams, nil
}

// IsUserInAnyTeam checks if a user is already in any team (as member)
func (r *TeamRepository) IsUserInAnyTeam(userID string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM team_members WHERE user_id = $1)`
	var exists bool
	err := r.db.QueryRow(query, userID).Scan(&exists)
	return exists, err
}
