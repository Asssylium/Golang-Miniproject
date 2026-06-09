package handler

import (
	"net/http"

	"capstone/asset-service/internal/model"
	"capstone/asset-service/internal/service"
	"capstone/pkg/response"

	"github.com/gin-gonic/gin"
)

type AssetHandler struct {
	svc service.AssetService
}

func NewAssetHandler(svc service.AssetService) *AssetHandler {
	return &AssetHandler{svc: svc}
}

// ─── Folders ──────────────────────────────────────────────────────────────────

// POST /api/v1/folders
func (h *AssetHandler) CreateFolder(c *gin.Context) {
	var req model.CreateFolderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Err(c, http.StatusBadRequest, err.Error())
		return
	}
	callerID, _ := c.Get("userID")
	folder, err := h.svc.CreateFolder(c.Request.Context(), callerID.(string), req.Name)
	if err != nil {
		response.Err(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Created(c, folder)
}

// GET /api/v1/folders
func (h *AssetHandler) ListFolders(c *gin.Context) {
	callerID, _ := c.Get("userID")
	folders, err := h.svc.ListFolders(c.Request.Context(), callerID.(string))
	if err != nil {
		response.Err(c, http.StatusInternalServerError, "failed to list folders")
		return
	}
	response.OK(c, folders)
}

// GET /api/v1/folders/:id
func (h *AssetHandler) GetFolder(c *gin.Context) {
	callerID, _ := c.Get("userID")
	callerRole, _ := c.Get("role")
	folder, err := h.svc.GetFolder(c.Request.Context(), callerID.(string), callerRole.(string), c.Param("id"))
	if err != nil {
		response.Err(c, assetErrStatus(err), err.Error())
		return
	}
	response.OK(c, folder)
}

// PUT /api/v1/folders/:id
func (h *AssetHandler) UpdateFolder(c *gin.Context) {
	var req model.UpdateFolderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Err(c, http.StatusBadRequest, err.Error())
		return
	}
	callerID, _ := c.Get("userID")
	folder, err := h.svc.UpdateFolder(c.Request.Context(), callerID.(string), c.Param("id"), req.Name)
	if err != nil {
		response.Err(c, assetErrStatus(err), err.Error())
		return
	}
	response.OK(c, folder)
}

// DELETE /api/v1/folders/:id
func (h *AssetHandler) DeleteFolder(c *gin.Context) {
	callerID, _ := c.Get("userID")
	if err := h.svc.DeleteFolder(c.Request.Context(), callerID.(string), c.Param("id")); err != nil {
		response.Err(c, assetErrStatus(err), err.Error())
		return
	}
	response.Message(c, http.StatusOK, "folder deleted")
}

// POST /api/v1/folders/:id/share
func (h *AssetHandler) ShareFolder(c *gin.Context) {
	var req model.ShareRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Err(c, http.StatusBadRequest, err.Error())
		return
	}
	callerID, _ := c.Get("userID")
	if err := h.svc.ShareFolder(c.Request.Context(), callerID.(string), c.Param("id"), req.UserID, req.Permission); err != nil {
		response.Err(c, assetErrStatus(err), err.Error())
		return
	}
	response.Message(c, http.StatusOK, "folder shared")
}

// DELETE /api/v1/folders/:id/share/:userId
func (h *AssetHandler) RevokeFolder(c *gin.Context) {
	callerID, _ := c.Get("userID")
	if err := h.svc.RevokeFolder(c.Request.Context(), callerID.(string), c.Param("id"), c.Param("userId")); err != nil {
		response.Err(c, assetErrStatus(err), err.Error())
		return
	}
	response.Message(c, http.StatusOK, "folder access revoked")
}

// ─── Notes ────────────────────────────────────────────────────────────────────

// GET /api/v1/folders/:id/notes
func (h *AssetHandler) ListNotes(c *gin.Context) {
	callerID, _ := c.Get("userID")
	callerRole, _ := c.Get("role")
	notes, err := h.svc.ListNotesByFolder(c.Request.Context(), callerID.(string), callerRole.(string), c.Param("id"))
	if err != nil {
		response.Err(c, assetErrStatus(err), err.Error())
		return
	}
	response.OK(c, notes)
}

// POST /api/v1/folders/:id/notes
func (h *AssetHandler) CreateNote(c *gin.Context) {
	var req model.CreateNoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Err(c, http.StatusBadRequest, err.Error())
		return
	}
	callerID, _ := c.Get("userID")
	note, err := h.svc.CreateNote(c.Request.Context(), callerID.(string), c.Param("id"), req.Title, req.Content)
	if err != nil {
		response.Err(c, assetErrStatus(err), err.Error())
		return
	}
	response.Created(c, note)
}

// GET /api/v1/notes/:id
func (h *AssetHandler) GetNote(c *gin.Context) {
	callerID, _ := c.Get("userID")
	callerRole, _ := c.Get("role")
	note, err := h.svc.GetNote(c.Request.Context(), callerID.(string), callerRole.(string), c.Param("id"))
	if err != nil {
		response.Err(c, assetErrStatus(err), err.Error())
		return
	}
	response.OK(c, note)
}

// PUT /api/v1/notes/:id
func (h *AssetHandler) UpdateNote(c *gin.Context) {
	var req model.UpdateNoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Err(c, http.StatusBadRequest, err.Error())
		return
	}
	callerID, _ := c.Get("userID")
	note, err := h.svc.UpdateNote(c.Request.Context(), callerID.(string), c.Param("id"), req.Title, req.Content)
	if err != nil {
		response.Err(c, assetErrStatus(err), err.Error())
		return
	}
	response.OK(c, note)
}

// DELETE /api/v1/notes/:id
func (h *AssetHandler) DeleteNote(c *gin.Context) {
	callerID, _ := c.Get("userID")
	if err := h.svc.DeleteNote(c.Request.Context(), callerID.(string), c.Param("id")); err != nil {
		response.Err(c, assetErrStatus(err), err.Error())
		return
	}
	response.Message(c, http.StatusOK, "note deleted")
}

// POST /api/v1/notes/:id/share
func (h *AssetHandler) ShareNote(c *gin.Context) {
	var req model.ShareRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Err(c, http.StatusBadRequest, err.Error())
		return
	}
	callerID, _ := c.Get("userID")
	if err := h.svc.ShareNote(c.Request.Context(), callerID.(string), c.Param("id"), req.UserID, req.Permission); err != nil {
		response.Err(c, assetErrStatus(err), err.Error())
		return
	}
	response.Message(c, http.StatusOK, "note shared")
}

// DELETE /api/v1/notes/:id/share/:userId
func (h *AssetHandler) RevokeNote(c *gin.Context) {
	callerID, _ := c.Get("userID")
	if err := h.svc.RevokeNote(c.Request.Context(), callerID.(string), c.Param("id"), c.Param("userId")); err != nil {
		response.Err(c, assetErrStatus(err), err.Error())
		return
	}
	response.Message(c, http.StatusOK, "note access revoked")
}

func assetErrStatus(err error) int {
	switch err {
	case service.ErrNotFound:
		return http.StatusNotFound
	case service.ErrForbidden:
		return http.StatusForbidden
	case service.ErrBadRequest:
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}
