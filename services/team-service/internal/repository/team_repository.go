package repository

import (
	"capstone/team-service/internal/model"

	"gorm.io/gorm"
)

type TeamRepository interface {
	Create(team *model.Team) error
	FindByID(id string) (*model.Team, error)
	FindAll() ([]model.Team, error)
	AddMember(member *model.TeamMember) error
	RemoveMember(teamID, userID string) error
	FindMember(teamID, userID string) (*model.TeamMember, error)
	IsMemberOf(teamID, userID string) (bool, error)
	ListMembers(teamID string) ([]model.TeamMember, error)
	UpdateMemberRole(teamID, userID string, role model.TeamMemberRole) error
	CountManagersInTeam(teamID string) (int64, error)
}

type teamRepository struct{ db *gorm.DB }

func NewTeamRepository(db *gorm.DB) TeamRepository { return &teamRepository{db: db} }

func (r *teamRepository) Create(team *model.Team) error {
	return r.db.Create(team).Error
}

func (r *teamRepository) FindByID(id string) (*model.Team, error) {
	var t model.Team
	err := r.db.Preload("Members").Where("id = ?", id).First(&t).Error
	return &t, err
}

func (r *teamRepository) FindAll() ([]model.Team, error) {
	var teams []model.Team
	err := r.db.Preload("Members").Find(&teams).Error
	return teams, err
}

func (r *teamRepository) AddMember(member *model.TeamMember) error {
	return r.db.Create(member).Error
}

func (r *teamRepository) RemoveMember(teamID, userID string) error {
	return r.db.Where("team_id = ? AND user_id = ?", teamID, userID).Delete(&model.TeamMember{}).Error
}

func (r *teamRepository) FindMember(teamID, userID string) (*model.TeamMember, error) {
	var m model.TeamMember
	err := r.db.Where("team_id = ? AND user_id = ?", teamID, userID).First(&m).Error
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *teamRepository) IsMemberOf(teamID, userID string) (bool, error) {
	var count int64
	err := r.db.Model(&model.TeamMember{}).Where("team_id = ? AND user_id = ?", teamID, userID).Count(&count).Error
	return count > 0, err
}

func (r *teamRepository) ListMembers(teamID string) ([]model.TeamMember, error) {
	var members []model.TeamMember
	err := r.db.Where("team_id = ?", teamID).Find(&members).Error
	return members, err
}

func (r *teamRepository) UpdateMemberRole(teamID, userID string, role model.TeamMemberRole) error {
	return r.db.Model(&model.TeamMember{}).
		Where("team_id = ? AND user_id = ?", teamID, userID).
		Update("role", role).Error
}

func (r *teamRepository) CountManagersInTeam(teamID string) (int64, error) {
	var count int64
	err := r.db.Model(&model.TeamMember{}).
		Where("team_id = ? AND role IN ?", teamID, []string{string(model.RolePrimaryManager), string(model.RoleManager)}).
		Count(&count).Error
	return count, err
}
