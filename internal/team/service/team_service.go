package service

import (
    "context"
    "encoding/json"
    "fmt"
    "net/http"

    "github.com/Asssylium/golang-capstone/internal/common/errors"
    "github.com/Asssylium/golang-capstone/internal/team/models"
    "github.com/Asssylium/golang-capstone/internal/team/repository"
    "github.com/Asssylium/golang-capstone/pkg/httpclient"
)

// TeamService handles team business logic
type TeamService struct {
    repo           *repository.TeamRepository
    httpClient     *httpclient.Client
    authServiceURL string
}

// NewTeamService creates a new team service
func NewTeamService(repo *repository.TeamRepository, authServiceURL string) *TeamService {
    return &TeamService{
        repo:           repo,
        httpClient:     httpclient.NewClient(),
        authServiceURL: authServiceURL,
    }
}

// CreateTeam creates a new team
func (s *TeamService) CreateTeam(ctx context.Context, req *models.CreateTeamRequest, creatorID string) (*models.Team, error) {
    // Validate input
    if req.TeamName == "" {
        return nil, errors.NewBadRequestError("Team name is required")
    }

    if len(req.TeamName) < 3 || len(req.TeamName) > 100 {
        return nil, errors.NewBadRequestError("Team name must be between 3 and 100 characters")
    }

    // Verify creator exists and is a manager (Use creatorID here!)
    user, err := s.getUserFromAuthService(creatorID)
    if err != nil {
        return nil, errors.NewBadRequestError("User not found")
    }

    if user.Role != "manager" { 
        return nil, errors.NewBadRequestError("User must have manager role")
    }

    // Create team
    team := &models.Team{
        TeamName:  req.TeamName,
        CreatedBy: creatorID,
    }

    if err := s.repo.CreateTeam(team); err != nil {
        return nil, errors.NewInternalServerError("Failed to create team", err)
    }

    // Add creator as primary manager
    if err := s.repo.AddManager(team.TeamID, creatorID, true); err != nil {
        return nil, errors.NewInternalServerError("Failed to add primary manager", err)
    }

    return team, nil
}

// GetTeam retrieves a team with its managers and members
func (s *TeamService) GetTeam(ctx context.Context, teamID, userID string) (*models.TeamResponse, error) {
    // Get team
    team, err := s.repo.GetTeamByID(teamID)
    if err != nil {
        return nil, errors.NewInternalServerError("Failed to get team", err)
    }
    if team == nil {
        return nil, errors.NewNotFoundError("Team not found")
    }

    // Check if user is part of the team (Use underscores here!)
    isManager, _ := s.repo.IsManager(teamID, userID)
    isMember, _ := s.repo.IsMember(teamID, userID)

    if !isManager && !isMember {
        return nil, errors.NewForbiddenError("You are not part of this team")
    }

    // Get managers
    managers, err := s.repo.GetTeamManagers(teamID)
    if err != nil {
        return nil, errors.NewInternalServerError("Failed to get managers", err)
    }

    // Get members
    members, err := s.repo.GetTeamMembers(teamID)
    if err != nil {
        return nil, errors.NewInternalServerError("Failed to get members", err)
    }

    // Enrich with user details (Use underscore for loop index!)
    managerResponses := make([]models.TeamManagerResponse, 0)
    for _, manager := range managers {
        user, err := s.getUserFromAuthService(manager.UserID)
        if err != nil {
            continue // Skip if user not found
        }
        managerResponses = append(managerResponses, models.TeamManagerResponse{
            UserID:    user.UserID,
            Username:  user.Username,
            Email:     user.Email,
            IsPrimary: manager.IsPrimary,
            AddedAt:   manager.AddedAt,
        })
    }

    memberResponses := make([]models.TeamMemberResponse, 0)
    for _, member := range members {
        user, err := s.getUserFromAuthService(member.UserID)
        if err != nil {
            continue // Skip if user not found
        }
        memberResponses = append(memberResponses, models.TeamMemberResponse{
            UserID:   user.UserID,
            Username: user.Username,
            Email:    user.Email,
            AddedAt:  member.AddedAt,
            AddedBy:  member.AddedBy,
        })
    }

    return &models.TeamResponse{
        Team:     *team,
        Managers: managerResponses,
        Members:  memberResponses,
    }, nil
}

// GetUserTeams retrieves all teams a user is part of
func (s *TeamService) GetUserTeams(ctx context.Context, userID string) ([]*models.Team, error) {
    teams, err := s.repo.GetUserTeams(userID)
    if err != nil {
        return nil, errors.NewInternalServerError("Failed to get user teams", err)
    }
    return teams, nil
}

// AddManager adds a manager to a team
func (s *TeamService) AddManager(ctx context.Context, teamID, managerID, requestorID string) error {
    // Check if requestor is the primary manager
    isPrimary, err := s.repo.IsPrimaryManager(teamID, requestorID)
    if err != nil {
        return errors.NewInternalServerError("Failed to verify permissions", err)
    }

    if !isPrimary {
        return errors.NewForbiddenError("Only the primary manager can add other managers")
    }

    // Verify team exists
    team, err := s.repo.GetTeamByID(teamID)
    if err != nil {
        return errors.NewInternalServerError("Failed to get team", err)
    }
    if team == nil {
        return errors.NewNotFoundError("Team not found")
    }

    // Verify new manager exists and is a manager role (Keep user variable!)
    user, err := s.getUserFromAuthService(managerID)
    if err != nil {
        return errors.NewBadRequestError("User not found")
    }

    if user.Role != "manager" {
        return errors.NewBadRequestError("User must have manager role")
    }

    // Check if already a manager
    isAlreadyManager, err := s.repo.IsManager(teamID, managerID)
    if err != nil {
        return errors.NewInternalServerError("Failed to check manager status", err)
    }
    if isAlreadyManager {
        return errors.NewConflictError("User is already a manager of this team")
    }

    // Add as manager
    if err := s.repo.AddManager(teamID, managerID, false); err != nil {
        return errors.NewInternalServerError("Failed to add manager", err)
    }

    return nil
}

// RemoveManager removes a manager from a team
func (s *TeamService) RemoveManager(ctx context.Context, teamID, managerID, requestorID string) error {
    // Check if requestor is the primary manager
    isPrimary, err := s.repo.IsPrimaryManager(teamID, requestorID)
    if err != nil {
        return errors.NewInternalServerError("Failed to verify permissions", err)
    }

    if !isPrimary {
        return errors.NewForbiddenError("Only the primary manager can remove managers")
    }

    // Cannot remove primary manager
    isPrimaryTarget, err := s.repo.IsPrimaryManager(teamID, managerID)
    if err != nil {
        return errors.NewInternalServerError("Failed to check manager status", err)
    }

    if isPrimaryTarget {
        return errors.NewForbiddenError("Cannot remove the primary manager")
    }

    // Check if target is a manager
    isManager, err := s.repo.IsManager(teamID, managerID)
    if err != nil {
        return errors.NewInternalServerError("Failed to check manager status", err)
    }

    if !isManager {
        return errors.NewNotFoundError("User is not a manager of this team")
    }

    // Remove manager
    if err := s.repo.RemoveManager(teamID, managerID); err != nil {
        return errors.NewInternalServerError("Failed to remove manager", err)
    }

    return nil
}

// AddMember adds a member to a team
func (s *TeamService) AddMember(ctx context.Context, teamID, memberID, requestorID string) error {
    // Check if requestor is a manager of the team
    isManager, err := s.repo.IsManager(teamID, requestorID)
    if err != nil {
        return errors.NewInternalServerError("Failed to verify permissions", err)
    }

    if !isManager {
        return errors.NewForbiddenError("Only managers can add members")
    }

    // Verify team exists
    team, err := s.repo.GetTeamByID(teamID)
    if err != nil {
        return errors.NewInternalServerError("Failed to get team", err)
    }
    if team == nil {
        return errors.NewNotFoundError("Team not found")
    }

    // Verify new member exists (Use underscore here, we just need to know they exist!)
    _, err = s.getUserFromAuthService(memberID)
    if err != nil {
        return errors.NewBadRequestError("User not found")
    }

    // Check if user is already in this team
    isMember, err := s.repo.IsMember(teamID, memberID)
    if err != nil {
        return errors.NewInternalServerError("Failed to check member status", err)
    }
    if isMember {
        return errors.NewConflictError("User is already a member of this team")
    }

    // Business rule: Members can only be in one team
    inAnyTeam, err := s.repo.IsUserInAnyTeam(memberID)
    if err != nil {
        return errors.NewInternalServerError("Failed to check team membership", err)
    }
    if inAnyTeam {
        return errors.NewConflictError("User is already a member of another team")
    }

    // Add member
    if err := s.repo.AddMember(teamID, memberID, requestorID); err != nil {
        return errors.NewInternalServerError("Failed to add member", err)
    }

    return nil
}

// RemoveMember removes a member from a team
func (s *TeamService) RemoveMember(ctx context.Context, teamID, memberID, requestorID string) error {
    // Check if requestor is a manager of the team
    isManager, err := s.repo.IsManager(teamID, requestorID)
    if err != nil {
        return errors.NewInternalServerError("Failed to verify permissions", err)
    }

    if !isManager {
        return errors.NewForbiddenError("Only managers can remove members")
    }

    // Check if target is a member
    isMember, err := s.repo.IsMember(teamID, memberID)
    if err != nil {
        return errors.NewInternalServerError("Failed to check member status", err)
    }

    if !isMember {
        return errors.NewNotFoundError("User is not a member of this team")
    }

    // Remove member
    if err := s.repo.RemoveMember(teamID, memberID); err != nil {
        return errors.NewInternalServerError("Failed to remove member", err)
    }

    return nil
}

// getUserFromAuthService retrieves user info from Auth Service
func (s *TeamService) getUserFromAuthService(userID string) (*models.UserInfo, error) {
    url := fmt.Sprintf("%s/auth/users/%s", s.authServiceURL, userID)

    body, statusCode, err := s.httpClient.Get(url, nil)
    if err != nil {
        return nil, err
    }

    if statusCode != http.StatusOK {
        return nil, fmt.Errorf("auth service returned status %d", statusCode)
    }

    var user models.UserInfo
    if err := json.Unmarshal(body, &user); err != nil {
        return nil, fmt.Errorf("failed to unmarshal user: %w", err)
    }

    return &user, nil
}