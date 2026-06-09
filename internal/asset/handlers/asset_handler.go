package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/Asssylium/golang-capstone/internal/asset/models"
	"github.com/Asssylium/golang-capstone/internal/asset/service"
	"github.com/Asssylium/golang-capstone/internal/common/errors"
)

// AssetHandler handles HTTP requests for assets
type AssetHandler struct {
	service *service.AssetService
}

// NewAssetHandler creates a new asset handler
func NewAssetHandler(service *service.AssetService) *AssetHandler {
	return &AssetHandler{service: service}
}

// --- Folder Handlers ---

// CreateFolder handles folder creation
func (h *AssetHandler) CreateFolder(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondWithError(w, errors.NewUnauthorizedError("User ID not found"))
		return
	}

	var req models.CreateFolderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, errors.NewBadRequestError("Invalid request body"))
		return
	}

	folder, err := h.service.CreateFolder(r.Context(), &req, userID)
	if err != nil {
		respondWithError(w, err)
		return
	}

	respondWithJSON(w, http.StatusCreated, folder)
}

// GetFolder handles getting a folder with its notes
func (h *AssetHandler) GetFolder(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondWithError(w, errors.NewUnauthorizedError("User ID not found"))
		return
	}

	vars := mux.Vars(r)
	folderID := vars["id"]

	folder, err := h.service.GetFolder(r.Context(), folderID, userID)
	if err != nil {
		respondWithError(w, err)
		return
	}

	respondWithJSON(w, http.StatusOK, folder)
}

// ListFolders handles listing user's folders
func (h *AssetHandler) ListFolders(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondWithError(w, errors.NewUnauthorizedError("User ID not found"))
		return
	}

	folders, err := h.service.ListFolders(r.Context(), userID)
	if err != nil {
		respondWithError(w, err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"folders": folders,
		"count":   len(folders),
	})
}

// UpdateFolder handles updating a folder
func (h *AssetHandler) UpdateFolder(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondWithError(w, errors.NewUnauthorizedError("User ID not found"))
		return
	}

	vars := mux.Vars(r)
	folderID := vars["id"]

	var req models.UpdateFolderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, errors.NewBadRequestError("Invalid request body"))
		return
	}

	if err := h.service.UpdateFolder(r.Context(), folderID, &req, userID); err != nil {
		respondWithError(w, err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"message": "Folder updated successfully",
	})
}

// DeleteFolder handles deleting a folder
func (h *AssetHandler) DeleteFolder(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondWithError(w, errors.NewUnauthorizedError("User ID not found"))
		return
	}

	vars := mux.Vars(r)
	folderID := vars["id"]

	if err := h.service.DeleteFolder(r.Context(), folderID, userID); err != nil {
		respondWithError(w, err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"message": "Folder deleted successfully",
	})
}

// --- Note Handlers ---

// CreateNote handles note creation
func (h *AssetHandler) CreateNote(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondWithError(w, errors.NewUnauthorizedError("User ID not found"))
		return
	}

	var req models.CreateNoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, errors.NewBadRequestError("Invalid request body"))
		return
	}

	note, err := h.service.CreateNote(r.Context(), &req, userID)
	if err != nil {
		respondWithError(w, err)
		return
	}

	respondWithJSON(w, http.StatusCreated, note)
}

// GetNote handles getting a note
func (h *AssetHandler) GetNote(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondWithError(w, errors.NewUnauthorizedError("User ID not found"))
		return
	}

	vars := mux.Vars(r)
	noteID := vars["id"]

	note, err := h.service.GetNote(r.Context(), noteID, userID)
	if err != nil {
		respondWithError(w, err)
		return
	}

	respondWithJSON(w, http.StatusOK, note)
}

// UpdateNote handles updating a note
func (h *AssetHandler) UpdateNote(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondWithError(w, errors.NewUnauthorizedError("User ID not found"))
		return
	}

	vars := mux.Vars(r)
	noteID := vars["id"]

	var req models.UpdateNoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, errors.NewBadRequestError("Invalid request body"))
		return
	}

	if err := h.service.UpdateNote(r.Context(), noteID, &req, userID); err != nil {
		respondWithError(w, err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"message": "Note updated successfully",
	})
}

// DeleteNote handles deleting a note
func (h *AssetHandler) DeleteNote(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondWithError(w, errors.NewUnauthorizedError("User ID not found"))
		return
	}

	vars := mux.Vars(r)
	noteID := vars["id"]

	if err := h.service.DeleteNote(r.Context(), noteID, userID); err != nil {
		respondWithError(w, err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"message": "Note deleted successfully",
	})
}

// --- Sharing Handlers ---

// ShareResource handles sharing a resource
func (h *AssetHandler) ShareResource(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondWithError(w, errors.NewUnauthorizedError("User ID not found"))
		return
	}

	var req models.ShareResourceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, errors.NewBadRequestError("Invalid request body"))
		return
	}

	if err := h.service.ShareResource(r.Context(), &req, userID); err != nil {
		respondWithError(w, err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"message": "Resource shared successfully",
	})
}

// RevokeAccess handles revoking access to a resource
func (h *AssetHandler) RevokeAccess(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondWithError(w, errors.NewUnauthorizedError("User ID not found"))
		return
	}

	vars := mux.Vars(r)
	permissionID := vars["permissionId"]

	if err := h.service.RevokeAccess(r.Context(), permissionID, userID); err != nil {
		respondWithError(w, err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"message": "Access revoked successfully",
	})
}

// GetSharedWithMe handles getting resources shared with user
func (h *AssetHandler) GetSharedWithMe(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		respondWithError(w, errors.NewUnauthorizedError("User ID not found"))
		return
	}

	resources, err := h.service.GetSharedWithMe(r.Context(), userID)
	if err != nil {
		respondWithError(w, err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"resources": resources,
		"count":     len(resources),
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
