package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"github.com/Asssylium/golang-capstone/internal/auth/models"
	"github.com/Asssylium/golang-capstone/internal/auth/service"
	"github.com/Asssylium/golang-capstone/internal/common/errors"
)

// AuthHandler handles HTTP requests for authentication
type AuthHandler struct {
	service *service.AuthService
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(service *service.AuthService) *AuthHandler {
	return &AuthHandler{service: service}
}

// Register handles user registration
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, errors.NewBadRequestError("Invalid request body"))
		return
	}

	user, err := h.service.Register(&req)
	if err != nil {
		respondWithError(w, err)
		return
	}

	respondWithJSON(w, http.StatusCreated, map[string]interface{}{
		"message": "User registered successfully",
		"user":    user.ToResponse(),
	})
}

// Login handles user login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, errors.NewBadRequestError("Invalid request body"))
		return
	}

	loginResp, err := h.service.Login(&req)
	if err != nil {
		respondWithError(w, err)
		return
	}

	respondWithJSON(w, http.StatusOK, loginResp)
}

// Logout handles user logout
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	// Extract token from Authorization header
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		respondWithError(w, errors.NewUnauthorizedError("Authorization header required"))
		return
	}

	tokenParts := strings.Split(authHeader, " ")
	if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
		respondWithError(w, errors.NewUnauthorizedError("Invalid authorization header format"))
		return
	}

	token := tokenParts[1]
	if err := h.service.Logout(r.Context(), token); err != nil {
		respondWithError(w, err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"message": "Logged out successfully",
	})
}

// RefreshToken handles token refresh
func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	var req models.RefreshTokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, errors.NewBadRequestError("Invalid request body"))
		return
	}

	loginResp, err := h.service.RefreshToken(&req)
	if err != nil {
		respondWithError(w, err)
		return
	}

	respondWithJSON(w, http.StatusOK, loginResp)
}

// GetUser handles getting a user by ID
func (h *AuthHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["id"]

	user, err := h.service.GetUserByID(userID)
	if err != nil {
		respondWithError(w, err)
		return
	}

	respondWithJSON(w, http.StatusOK, user.ToResponse())
}

// ListUsers handles listing all users
func (h *AuthHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	// Get pagination parameters
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}

	users, total, err := h.service.ListUsers(page, pageSize)
	if err != nil {
		respondWithError(w, err)
		return
	}

	// Convert to response format
	userResponses := make([]models.UserResponse, len(users))
	for i, user := range users {
		userResponses[i] = user.ToResponse()
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"users":     userResponses,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// ValidateToken validates a JWT token (internal endpoint)
func (h *AuthHandler) ValidateToken(w http.ResponseWriter, r *http.Request) {
	// Extract token from Authorization header
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		respondWithError(w, errors.NewUnauthorizedError("Authorization header required"))
		return
	}

	tokenParts := strings.Split(authHeader, " ")
	if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
		respondWithError(w, errors.NewUnauthorizedError("Invalid authorization header format"))
		return
	}

	token := tokenParts[1]

	// Check if token is blacklisted
	isBlacklisted, err := h.service.IsTokenBlacklisted(r.Context(), token)
	if err != nil {
		respondWithError(w, errors.NewInternalServerError("Failed to check token status", err))
		return
	}

	if isBlacklisted {
		respondWithError(w, errors.NewUnauthorizedError("Token has been revoked"))
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"valid": true,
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
