package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/Asssylium/golang-capstone/internal/auth/models"
	"github.com/Asssylium/golang-capstone/internal/auth/repository"
	commonErrors "github.com/Asssylium/golang-capstone/internal/common/errors"
	"github.com/Asssylium/golang-capstone/internal/common/jwt"
	redisClient "github.com/Asssylium/golang-capstone/pkg/redis"
)

var (
	emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
)

// AuthService handles authentication business logic
type AuthService struct {
	repo       *repository.UserRepository
	jwtManager *jwt.JWTManager
	redis      *redisClient.Client
}

// NewAuthService creates a new auth service
func NewAuthService(repo *repository.UserRepository, jwtManager *jwt.JWTManager, redis *redisClient.Client) *AuthService {
	return &AuthService{
		repo:       repo,
		jwtManager: jwtManager,
		redis:      redis,
	}
}

// Register registers a new user
func (s *AuthService) Register(req *models.RegisterRequest) (*models.User, error) {
	// Validate input
	if err := s.validateRegistration(req); err != nil {
		return nil, err
	}

	// Check if user already exists
	existingUser, err := s.repo.GetByEmail(req.Email)
	if err != nil {
		return nil, commonErrors.NewInternalServerError("Failed to check existing user", err)
	}
	if existingUser != nil {
		return nil, commonErrors.NewConflictError("User with this email already exists")
	}

	// Check if username is taken
	existingUsername, err := s.repo.GetByUsername(req.Username)
	if err != nil {
		return nil, commonErrors.NewInternalServerError("Failed to check existing username", err)
	}
	if existingUsername != nil {
		return nil, commonErrors.NewConflictError("Username already taken")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		return nil, commonErrors.NewInternalServerError("Failed to hash password", err)
	}

	// Create user
	user := &models.User{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
		Role:         req.Role,
	}

	if err := s.repo.Create(user); err != nil {
		return nil, commonErrors.NewInternalServerError("Failed to create user", err)
	}

	return user, nil
}

// Login authenticates a user and returns tokens
func (s *AuthService) Login(req *models.LoginRequest) (*models.LoginResponse, error) {
	// Validate input
	if req.Email == "" || req.Password == "" {
		return nil, commonErrors.NewBadRequestError("Email and password are required")
	}

	// Get user by email
	user, err := s.repo.GetByEmail(req.Email)
	if err != nil {
		return nil, commonErrors.NewInternalServerError("Failed to get user", err)
	}
	if user == nil {
		return nil, commonErrors.NewUnauthorizedError("Invalid email or password")
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, commonErrors.NewUnauthorizedError("Invalid email or password")
	}

	// Generate access token
	accessToken, err := s.jwtManager.GenerateAccessToken(user.UserID, user.Email, user.Username, user.Role)
	if err != nil {
		return nil, commonErrors.NewInternalServerError("Failed to generate access token", err)
	}

	// Generate refresh token
	refreshToken, err := s.jwtManager.GenerateRefreshToken(user.UserID)
	if err != nil {
		return nil, commonErrors.NewInternalServerError("Failed to generate refresh token", err)
	}

	// Hash refresh token and save to database
	tokenHash := hashToken(refreshToken)
	refreshTokenModel := &models.RefreshToken{
		UserID:    user.UserID,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().Add(168 * time.Hour), // 7 days
	}

	if err := s.repo.SaveRefreshToken(refreshTokenModel); err != nil {
		return nil, commonErrors.NewInternalServerError("Failed to save refresh token", err)
	}

	return &models.LoginResponse{
		User:         user.ToResponse(),
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    900, // 15 minutes in seconds
	}, nil
}

// Logout logs out a user by blacklisting their token
func (s *AuthService) Logout(ctx context.Context, accessToken string) error {
	// Get token expiry
	expiry, err := s.jwtManager.GetTokenExpiry(accessToken)
	if err != nil {
		return commonErrors.NewBadRequestError("Invalid token")
	}

	// Add token to Redis blacklist
	ttl := time.Until(expiry)
	if ttl > 0 {
		key := fmt.Sprintf("blacklist:%s", accessToken)
		if err := s.redis.SetWithExpiry(ctx, key, "1", ttl); err != nil {
			return commonErrors.NewInternalServerError("Failed to blacklist token", err)
		}
	}

	return nil
}

// RefreshToken refreshes an access token using a refresh token
func (s *AuthService) RefreshToken(req *models.RefreshTokenRequest) (*models.LoginResponse, error) {
	// Validate refresh token
	claims, err := s.jwtManager.ValidateToken(req.RefreshToken)
	if err != nil {
		return nil, commonErrors.NewUnauthorizedError("Invalid refresh token")
	}

	// Check if refresh token exists in database
	tokenHash := hashToken(req.RefreshToken)
	refreshToken, err := s.repo.GetRefreshToken(tokenHash)
	if err != nil {
		return nil, commonErrors.NewInternalServerError("Failed to verify refresh token", err)
	}
	if refreshToken == nil {
		return nil, commonErrors.NewUnauthorizedError("Invalid or expired refresh token")
	}

	// Get user
	user, err := s.repo.GetByID(claims.UserID)
	if err != nil {
		return nil, commonErrors.NewInternalServerError("Failed to get user", err)
	}
	if user == nil {
		return nil, commonErrors.NewUnauthorizedError("User not found")
	}

	// Generate new access token
	accessToken, err := s.jwtManager.GenerateAccessToken(user.UserID, user.Email, user.Username, user.Role)
	if err != nil {
		return nil, commonErrors.NewInternalServerError("Failed to generate access token", err)
	}

	return &models.LoginResponse{
		User:         user.ToResponse(),
		AccessToken:  accessToken,
		RefreshToken: req.RefreshToken, // Return the same refresh token
		ExpiresIn:    900,
	}, nil
}

// IsTokenBlacklisted checks if a token is blacklisted
func (s *AuthService) IsTokenBlacklisted(ctx context.Context, token string) (bool, error) {
	key := fmt.Sprintf("blacklist:%s", token)
	exists, err := s.redis.Exists(ctx, key)
	if err != nil {
		return false, err
	}
	return exists, nil
}

// GetUserByID retrieves a user by ID
func (s *AuthService) GetUserByID(userID string) (*models.User, error) {
	user, err := s.repo.GetByID(userID)
	if err != nil {
		return nil, commonErrors.NewInternalServerError("Failed to get user", err)
	}
	if user == nil {
		return nil, commonErrors.NewNotFoundError("User not found")
	}
	return user, nil
}

// ListUsers retrieves all users with pagination
func (s *AuthService) ListUsers(page, pageSize int) ([]*models.User, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize

	users, err := s.repo.List(pageSize, offset)
	if err != nil {
		return nil, 0, commonErrors.NewInternalServerError("Failed to list users", err)
	}

	total, err := s.repo.Count()
	if err != nil {
		return nil, 0, commonErrors.NewInternalServerError("Failed to count users", err)
	}

	return users, total, nil
}

// validateRegistration validates registration input
func (s *AuthService) validateRegistration(req *models.RegisterRequest) error {
	if req.Username == "" {
		return commonErrors.NewBadRequestError("Username is required")
	}

	if len(req.Username) < 3 || len(req.Username) > 50 {
		return commonErrors.NewBadRequestError("Username must be between 3 and 50 characters")
	}

	if req.Email == "" {
		return commonErrors.NewBadRequestError("Email is required")
	}

	if !emailRegex.MatchString(req.Email) {
		return commonErrors.NewBadRequestError("Invalid email format")
	}

	if req.Password == "" {
		return commonErrors.NewBadRequestError("Password is required")
	}

	if len(req.Password) < 6 {
		return commonErrors.NewBadRequestError("Password must be at least 6 characters")
	}

	if req.Role != "manager" && req.Role != "member" {
		return commonErrors.NewBadRequestError("Role must be 'manager' or 'member'")
	}

	return nil
}

// hashToken hashes a token using SHA256
func hashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}
