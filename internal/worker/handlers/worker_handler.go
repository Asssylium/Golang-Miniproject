package handlers

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/Asssylium/golang-capstone/internal/common/errors"
	"github.com/Asssylium/golang-capstone/internal/worker/processor"
)

// WorkerHandler handles HTTP requests for worker service
type WorkerHandler struct {
	processor *processor.ImportProcessor
}

// NewWorkerHandler creates a new worker handler
func NewWorkerHandler(processor *processor.ImportProcessor) *WorkerHandler {
	return &WorkerHandler{processor: processor}
}

// ImportUsers handles bulk user import from CSV
func (h *WorkerHandler) ImportUsers(w http.ResponseWriter, r *http.Request) {
	// Read file from multipart form
	err := r.ParseMultipartForm(10 << 20) // 10 MB max
	if err != nil {
		respondWithError(w, errors.NewBadRequestError("Failed to parse form"))
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		respondWithError(w, errors.NewBadRequestError("File is required"))
		return
	}
	defer file.Close()

	// Read file content
	content, err := io.ReadAll(file)
	if err != nil {
		respondWithError(w, errors.NewInternalServerError("Failed to read file", err))
		return
	}

	// Process CSV
	jobID, err := h.processor.ProcessCSV(content)
	if err != nil {
		respondWithError(w, errors.NewBadRequestError(err.Error()))
		return
	}

	respondWithJSON(w, http.StatusAccepted, map[string]interface{}{
		"message": "Import job started",
		"job_id":  jobID,
	})
}

// GetJobStatus handles getting import job status
func (h *WorkerHandler) GetJobStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	jobID := vars["jobId"]

	job, err := h.processor.GetJobStatus(r.Context(), jobID)
	if err != nil {
		respondWithError(w, errors.NewNotFoundError("Job not found"))
		return
	}

	respondWithJSON(w, http.StatusOK, job)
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
