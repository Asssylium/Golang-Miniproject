package handler

import (
	"net/http"
	"strconv"
	"strings"

	"capstone/auth-service/internal/model"
	"capstone/auth-service/internal/service"
	"capstone/pkg/response"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	svc service.AuthService
}

func NewUserHandler(svc service.AuthService) *UserHandler {
	return &UserHandler{svc: svc}
}

// POST /api/v1/auth/register
func (h *UserHandler) Register(c *gin.Context) {
	var req model.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Err(c, http.StatusBadRequest, err.Error())
		return
	}

	user, err := h.svc.Register(req)
	if err != nil {
		switch err {
		case service.ErrEmailTaken, service.ErrUsernameTaken:
			response.Err(c, http.StatusConflict, err.Error())
		default:
			response.Err(c, http.StatusInternalServerError, "registration failed")
		}
		return
	}

	response.Created(c, user.ToResponse())
}

// POST /api/v1/auth/login
func (h *UserHandler) Login(c *gin.Context) {
	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Err(c, http.StatusBadRequest, err.Error())
		return
	}

	token, user, err := h.svc.Login(req)
	if err != nil {
		switch err {
		case service.ErrInvalidCreds:
			response.Err(c, http.StatusUnauthorized, err.Error())
		default:
			response.Err(c, http.StatusInternalServerError, "login failed")
		}
		return
	}

	response.OK(c, gin.H{
		"token": token,
		"user":  user.ToResponse(),
	})
}

// POST /api/v1/auth/logout
func (h *UserHandler) Logout(c *gin.Context) {
	token, _ := c.Get("token")
	if err := h.svc.Logout(c.Request.Context(), token.(string)); err != nil {
		response.Err(c, http.StatusInternalServerError, "logout failed")
		return
	}
	response.Message(c, http.StatusOK, "logged out successfully")
}

// GET /api/v1/users
func (h *UserHandler) ListUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	users, total, err := h.svc.ListUsers(page, limit)
	if err != nil {
		response.Err(c, http.StatusInternalServerError, "failed to fetch users")
		return
	}

	var resp []model.UserResponse
	for _, u := range users {
		resp = append(resp, u.ToResponse())
	}
	response.OK(c, gin.H{
		"users": resp,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

// GET /api/v1/users/:id
func (h *UserHandler) GetUser(c *gin.Context) {
	id := strings.TrimSpace(c.Param("id"))
	user, err := h.svc.GetUser(id)
	if err != nil {
		if err == service.ErrUserNotFound {
			response.Err(c, http.StatusNotFound, "user not found")
		} else {
			response.Err(c, http.StatusInternalServerError, "failed to fetch user")
		}
		return
	}
	response.OK(c, user.ToResponse())
}
