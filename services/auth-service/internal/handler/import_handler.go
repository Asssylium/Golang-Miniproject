package handler

import (
	"net/http"
	"strconv"

	"capstone/auth-service/internal/service"
	"capstone/auth-service/internal/worker"
	"capstone/pkg/response"

	"github.com/gin-gonic/gin"
)

type ImportHandler struct {
	svc service.AuthService
}

func NewImportHandler(svc service.AuthService) *ImportHandler {
	return &ImportHandler{svc: svc}
}

// POST /api/v1/import-users
// Accepts multipart/form-data with field "file" containing a CSV.
func (h *ImportHandler) ImportUsers(c *gin.Context) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		response.Err(c, http.StatusBadRequest, "file field is required (multipart/form-data)")
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		response.Err(c, http.StatusInternalServerError, "failed to open uploaded file")
		return
	}
	defer file.Close()

	workers, _ := strconv.Atoi(c.DefaultQuery("workers", "10"))
	summary := worker.Run(file, h.svc, workers)
	response.OK(c, summary)
}
