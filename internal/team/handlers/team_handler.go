package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/Asssylium/golang-capstone/internal/common/errors"
	"github.com/Asssylium/golang-capstone/internal/team/models"
	"github.com/Asssylium/golang-capstone/internal/team/service"
)

// TeamHandler handles HTTP requests for teams
type TeamHandler struct {
	service *service.TeamService
}

// NewTeamHandler creates a new team handler
func NewTeamHandler(service *service.TeamService) *TeamHandler {
	return &TeamHandler{service: service}
}

// CreateTeam handles team creation
func (h *TeamHandler) CreateTeam(w http.ResponseWriter, r *http.Request) {
	// Get user ID from context (set by API Gateway)
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondWithError(w, errors.NewUnauthorizedError("User ID not found"))
		return
	}

	var req models.CreateTeamRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, errors.NewBadRequestError("Invalid request body"))
		return
	}

	team, err := h.service.CreateTeam(r.Context(), &req, userID)
	if err != nil {
		respondWithError(w, err)
		return
	}

	respondWithJSON(w, http.StatusCreated, map[string]interface{}{
		"message": "Team created successfully",
		"team":    team,
	})
}

// GetTeam handles getting a team by ID
func (h *TeamHandler) GetTeam(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondWithError(w, errors.NewUnauthorizedError("User ID not found"))
		return
	}

	vars := mux.Vars(r)
	teamID := vars["id"]

	teamResp, err := h.service.GetTeam(r.Context(), teamID, userID)
	if err != nil {
		respondWithError(w, err)
		return
	}

	respondWithJSON(w, http.StatusOK, teamResp)
}

// GetUserTeams handles getting all teams for a user
func (h *TeamHandler) GetUserTeams(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondWithError(w, errors.NewUnauthorizedError("User ID not found"))
		return
	}

	teams, err := h.service.GetUserTeams(r.Context(), userID)
	if err != nil {
		respondWithError(w, err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"teams": teams,
		"count": len(teams),
	})
}

// AddManager handles adding a manager to a team
func (h *TeamHandler) AddManager(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondWithError(w, errors.NewUnauthorizedError("User ID not found"))
		return
	}

	vars := mux.Vars(r)
	teamID := vars["id"]

	var req models.AddManagerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, errors.NewBadRequestError("Invalid request body"))
		return
	}

	if err := h.service.AddManager(r.Context(), teamID, req.UserID, userID); err != nil {
		respondWithError(w, err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"message": "Manager added successfully",
	})
}

// RemoveManager handles removing a manager from a team
func (h *TeamHandler) RemoveManager(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondWithError(w, errors.NewUnauthorizedError("User ID not found"))
		return
	}

	vars := mux.Vars(r)
	teamID := vars["id"]
	managerID := vars["userId"]

	if err := h.service.RemoveManager(r.Context(), teamID, managerID, userID); err != nil {
		respondWithError(w, err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"message": "Manager removed successfully",
	})
}

// AddMember handles adding a member to a team
func (h *TeamHandler) AddMember(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondWithError(w, errors.NewUnauthorizedError("User ID not found"))
		return
	}

	vars := mux.Vars(r)
	teamID := vars["id"]

	var req models.AddMemberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, errors.NewBadRequestError("Invalid request body"))
		return
	}

	if err := h.service.AddMember(r.Context(), teamID, req.UserID, userID); err != nil {
		respondWithError(w, err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"message": "Member added successfully",
	})
}

// RemoveMember handles removing a member from a team
func (h *TeamHandler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondWithError(w, errors.NewUnauthorizedError("User ID not found"))
		return
	}

	vars := mux.Vars(r)
	teamID := vars["id"]
	memberID := vars["userId"]

	if err := h.service.RemoveMember(r.Context(), teamID, memberID, userID); err != nil {
		respondWithError(w, err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"message": "Member removed successfully",
	})
}

// Helper functions
func respondWithJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

func respondWithError(w http.ResponseWriter, err error) {
	var statusCode int
	var message string

	if appErr, ok := err.(*errors.AppError); ok {
		statusCode = appErr.Code
		message = appErr.Message
	} else {
		statusCode = http.StatusInternalServerError
		message = "Internal server error"
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(errors.ErrorResponse{
		Error:   http.StatusText(statusCode),
		Message: message,
	})
}
