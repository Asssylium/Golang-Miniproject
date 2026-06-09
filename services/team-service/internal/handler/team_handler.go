package handler

import (
	"net/http"

	"capstone/team-service/internal/model"
	"capstone/team-service/internal/service"
	"capstone/pkg/response"

	"github.com/gin-gonic/gin"
)

type TeamHandler struct {
	svc service.TeamService
}

func NewTeamHandler(svc service.TeamService) *TeamHandler {
	return &TeamHandler{svc: svc}
}

// POST /api/v1/teams
func (h *TeamHandler) CreateTeam(c *gin.Context) {
	var req model.CreateTeamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Err(c, http.StatusBadRequest, err.Error())
		return
	}
	callerID, _ := c.Get("userID")
	team, err := h.svc.CreateTeam(c.Request.Context(), req.Name, callerID.(string))
	if err != nil {
		response.Err(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Created(c, buildTeamResponse(team))
}

// GET /api/v1/teams
func (h *TeamHandler) ListTeams(c *gin.Context) {
	teams, err := h.svc.ListTeams()
	if err != nil {
		response.Err(c, http.StatusInternalServerError, "failed to list teams")
		return
	}
	var resp []model.TeamResponse
	for i := range teams {
		resp = append(resp, buildTeamResponse(&teams[i]))
	}
	response.OK(c, resp)
}

// GET /api/v1/teams/:id
func (h *TeamHandler) GetTeam(c *gin.Context) {
	team, err := h.svc.GetTeam(c.Param("id"))
	if err != nil {
		if err == service.ErrTeamNotFound {
			response.Err(c, http.StatusNotFound, "team not found")
		} else {
			response.Err(c, http.StatusInternalServerError, err.Error())
		}
		return
	}
	response.OK(c, buildTeamResponse(team))
}

// POST /api/v1/teams/:id/members
func (h *TeamHandler) AddMember(c *gin.Context) {
	var req model.AddMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Err(c, http.StatusBadRequest, err.Error())
		return
	}
	callerID, _ := c.Get("userID")
	if err := h.svc.AddMember(c.Request.Context(), c.Param("id"), callerID.(string), req.UserID); err != nil {
		statusCode := errToStatus(err)
		response.Err(c, statusCode, err.Error())
		return
	}
	response.Message(c, http.StatusOK, "member added")
}

// DELETE /api/v1/teams/:id/members/:userId
func (h *TeamHandler) RemoveMember(c *gin.Context) {
	callerID, _ := c.Get("userID")
	if err := h.svc.RemoveMember(c.Request.Context(), c.Param("id"), callerID.(string), c.Param("userId")); err != nil {
		response.Err(c, errToStatus(err), err.Error())
		return
	}
	response.Message(c, http.StatusOK, "member removed")
}

// POST /api/v1/teams/:id/managers
func (h *TeamHandler) AddManager(c *gin.Context) {
	var req model.AddManagerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Err(c, http.StatusBadRequest, err.Error())
		return
	}
	callerID, _ := c.Get("userID")
	if err := h.svc.AddManager(c.Request.Context(), c.Param("id"), callerID.(string), req.UserID); err != nil {
		response.Err(c, errToStatus(err), err.Error())
		return
	}
	response.Message(c, http.StatusOK, "manager added")
}

// DELETE /api/v1/teams/:id/managers/:userId
func (h *TeamHandler) RemoveManager(c *gin.Context) {
	callerID, _ := c.Get("userID")
	if err := h.svc.RemoveManager(c.Request.Context(), c.Param("id"), callerID.(string), c.Param("userId")); err != nil {
		response.Err(c, errToStatus(err), err.Error())
		return
	}
	response.Message(c, http.StatusOK, "manager removed")
}

// GET /api/v1/teams/:id/members/check?manager=<managerID>&member=<memberID>
// Internal helper used by the asset-service.
func (h *TeamHandler) IsManagerOf(c *gin.Context) {
	managerID := c.Query("manager")
	memberID := c.Query("member")
	ok, err := h.svc.IsManagerOf(managerID, memberID)
	if err != nil {
		response.Err(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, gin.H{"is_manager": ok})
}

// ─── helpers ──────────────────────────────────────────────────────────────────

func buildTeamResponse(t *model.Team) model.TeamResponse {
	var members []model.TeamMemberResponse
	for _, m := range t.Members {
		members = append(members, model.TeamMemberResponse{UserID: m.UserID, Role: m.Role})
	}
	return model.TeamResponse{ID: t.ID, Name: t.Name, Members: members, CreatedAt: t.CreatedAt}
}

func errToStatus(err error) int {
	switch err {
	case service.ErrForbidden, service.ErrCannotRemovePrimary:
		return http.StatusForbidden
	case service.ErrTeamNotFound:
		return http.StatusNotFound
	case service.ErrAlreadyMember:
		return http.StatusConflict
	case service.ErrNotMember:
		return http.StatusNotFound
	default:
		return http.StatusInternalServerError
	}
}
