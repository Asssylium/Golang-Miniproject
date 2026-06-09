package service

import (
	"context"
	"errors"
	"fmt"

	"capstone/team-service/internal/model"
	"capstone/team-service/internal/repository"
	"capstone/pkg/events"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

var (
	ErrTeamNotFound       = errors.New("team not found")
	ErrAlreadyMember      = errors.New("user is already a team member")
	ErrNotMember          = errors.New("user is not a member of this team")
	ErrForbidden          = errors.New("insufficient permissions for this action")
	ErrCannotRemovePrimary = errors.New("cannot remove the primary manager")
)

type TeamService interface {
	CreateTeam(ctx context.Context, name, creatorID string) (*model.Team, error)
	GetTeam(id string) (*model.Team, error)
	ListTeams() ([]model.Team, error)
	AddMember(ctx context.Context, teamID, requesterID, targetUserID string) error
	RemoveMember(ctx context.Context, teamID, requesterID, targetUserID string) error
	AddManager(ctx context.Context, teamID, requesterID, targetUserID string) error
	RemoveManager(ctx context.Context, teamID, requesterID, targetUserID string) error
	// Used by asset-service via inter-service call: is userID a member of any team where managerID is a manager?
	IsManagerOf(managerID, memberID string) (bool, error)
}

type teamService struct {
	repo      repository.TeamRepository
	publisher *events.Publisher
	rdb       *redis.Client
}

func NewTeamService(repo repository.TeamRepository, pub *events.Publisher, rdb *redis.Client) TeamService {
	return &teamService{repo: repo, publisher: pub, rdb: rdb}
}

func (s *teamService) CreateTeam(ctx context.Context, name, creatorID string) (*model.Team, error) {
	team := &model.Team{ID: uuid.New().String(), Name: name}
	if err := s.repo.Create(team); err != nil {
		return nil, err
	}
	// Creator becomes primary manager automatically.
	if err := s.repo.AddMember(&model.TeamMember{
		TeamID: team.ID,
		UserID: creatorID,
		Role:   model.RolePrimaryManager,
	}); err != nil {
		return nil, err
	}

	s.emit(ctx, events.ExchangeTeamActivity, events.EvtTeamCreated, map[string]string{
		"team_id":    team.ID,
		"team_name":  name,
		"creator_id": creatorID,
	})
	_ = s.invalidateTeamCache(ctx, team.ID)
	return team, nil
}

func (s *teamService) GetTeam(id string) (*model.Team, error) {
	team, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTeamNotFound
		}
		return nil, err
	}
	return team, nil
}

func (s *teamService) ListTeams() ([]model.Team, error) {
	return s.repo.FindAll()
}

func (s *teamService) AddMember(ctx context.Context, teamID, requesterID, targetUserID string) error {
	if err := s.assertIsManager(teamID, requesterID); err != nil {
		return err
	}
	if exists, _ := s.repo.IsMemberOf(teamID, targetUserID); exists {
		return ErrAlreadyMember
	}
	if err := s.repo.AddMember(&model.TeamMember{TeamID: teamID, UserID: targetUserID, Role: model.RoleMember}); err != nil {
		return err
	}
	s.emit(ctx, events.ExchangeTeamActivity, events.EvtMemberAdded, map[string]string{
		"team_id": teamID, "user_id": targetUserID,
	})
	_ = s.invalidateTeamCache(ctx, teamID)
	return nil
}

func (s *teamService) RemoveMember(ctx context.Context, teamID, requesterID, targetUserID string) error {
	if err := s.assertIsManager(teamID, requesterID); err != nil {
		return err
	}
	member, err := s.repo.FindMember(teamID, targetUserID)
	if err != nil {
		return ErrNotMember
	}
	if member.Role == model.RolePrimaryManager {
		return ErrCannotRemovePrimary
	}
	if err := s.repo.RemoveMember(teamID, targetUserID); err != nil {
		return err
	}
	s.emit(ctx, events.ExchangeTeamActivity, events.EvtMemberRemoved, map[string]string{
		"team_id": teamID, "user_id": targetUserID,
	})
	_ = s.invalidateTeamCache(ctx, teamID)
	return nil
}

// AddManagerpromotes a member to manager. Only the primary manager can do this.
func (s *teamService) AddManager(ctx context.Context, teamID, requesterID, targetUserID string) error {
	if err := s.assertIsPrimaryManager(teamID, requesterID); err != nil {
		return err
	}
	member, err := s.repo.FindMember(teamID, targetUserID)
	if err != nil {
		// User is not yet in the team — add them as manager.
		if err := s.repo.AddMember(&model.TeamMember{TeamID: teamID, UserID: targetUserID, Role: model.RoleManager}); err != nil {
			return err
		}
	} else {
		if member.Role == model.RolePrimaryManager {
			return fmt.Errorf("user is already the primary manager")
		}
		if err := s.repo.UpdateMemberRole(teamID, targetUserID, model.RoleManager); err != nil {
			return err
		}
	}
	s.emit(ctx, events.ExchangeTeamActivity, events.EvtManagerAdded, map[string]string{
		"team_id": teamID, "user_id": targetUserID,
	})
	_ = s.invalidateTeamCache(ctx, teamID)
	return nil
}

// RemoveManagerdemotes a manager to member. Only the primary manager can do this.
func (s *teamService) RemoveManager(ctx context.Context, teamID, requesterID, targetUserID string) error {
	if err := s.assertIsPrimaryManager(teamID, requesterID); err != nil {
		return err
	}
	member, err := s.repo.FindMember(teamID, targetUserID)
	if err != nil {
		return ErrNotMember
	}
	if member.Role == model.RolePrimaryManager {
		return ErrCannotRemovePrimary
	}
	if err := s.repo.UpdateMemberRole(teamID, targetUserID, model.RoleMember); err != nil {
		return err
	}
	s.emit(ctx, events.ExchangeTeamActivity, events.EvtManagerRemoved, map[string]string{
		"team_id": teamID, "user_id": targetUserID,
	})
	_ = s.invalidateTeamCache(ctx, teamID)
	return nil
}

func (s *teamService) IsManagerOf(managerID, memberID string) (bool, error) {
	teams, err := s.repo.FindAll()
	if err != nil {
		return false, err
	}
	for _, team := range teams {
		managerInTeam := false
		memberInTeam := false
		for _, m := range team.Members {
			if m.UserID == managerID && (m.Role == model.RolePrimaryManager || m.Role == model.RoleManager) {
				managerInTeam = true
			}
			if m.UserID == memberID {
				memberInTeam = true
			}
		}
		if managerInTeam && memberInTeam {
			return true, nil
		}
	}
	return false, nil
}

// ─── helpers ──────────────────────────────────────────────────────────────────

func (s *teamService) assertIsManager(teamID, userID string) error {
	member, err := s.repo.FindMember(teamID, userID)
	if err != nil {
		return ErrForbidden
	}
	if member.Role == model.RoleMember {
		return ErrForbidden
	}
	return nil
}

func (s *teamService) assertIsPrimaryManager(teamID, userID string) error {
	member, err := s.repo.FindMember(teamID, userID)
	if err != nil {
		return ErrForbidden
	}
	if member.Role != model.RolePrimaryManager {
		return ErrForbidden
	}
	return nil
}

func (s *teamService) invalidateTeamCache(ctx context.Context, teamID string) error {
	return s.rdb.Del(ctx, fmt.Sprintf("team:%s:members", teamID)).Err()
}

func (s *teamService) emit(ctx context.Context, exchange, evtType string, payload interface{}) {
	if s.publisher != nil {
		_ = s.publisher.Publish(ctx, exchange, evtType, payload)
	}
}
