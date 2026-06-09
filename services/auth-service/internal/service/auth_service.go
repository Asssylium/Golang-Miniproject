package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"capstone/auth-service/internal/model"
	"capstone/auth-service/internal/repository"
	jwtutil "capstone/pkg/jwt"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	ErrEmailTaken    = errors.New("email already in use")
	ErrUsernameTaken = errors.New("username already in use")
	ErrInvalidCreds  = errors.New("invalid email or password")
	ErrUserNotFound  = errors.New("user not found")
)

type AuthService interface {
	Register(req model.RegisterRequest) (*model.User, error)
	Login(req model.LoginRequest) (string, *model.User, error)
	Logout(ctx context.Context, token string) error
	IsTokenBlacklisted(ctx context.Context, token string) (bool, error)
	GetUser(id string) (*model.User, error)
	ListUsers(page, limit int) ([]model.User, int64, error)
}

type authService struct {
	repo      repository.UserRepository
	redisClient *redis.Client
	jwtSecret string
}

func NewAuthService(repo repository.UserRepository, rc *redis.Client, secret string) AuthService {
	return &authService{repo: repo, redisClient: rc, jwtSecret: secret}
}

func (s *authService) Register(req model.RegisterRequest) (*model.User, error) {
	if exists, _ := s.repo.ExistsByEmail(req.Email); exists {
		return nil, ErrEmailTaken
	}
	if exists, _ := s.repo.ExistsByUsername(req.Username); exists {
		return nil, ErrUsernameTaken
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user := &model.User{
		ID:           uuid.New().String(),
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: string(hash),
		Role:         req.Role,
	}
	if err := s.repo.Create(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *authService) Login(req model.LoginRequest) (string, *model.User, error) {
	user, err := s.repo.FindByEmail(req.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil, ErrInvalidCreds
		}
		return "", nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return "", nil, ErrInvalidCreds
	}

	token, err := jwtutil.Generate(s.jwtSecret, user.ID, user.Username, user.Email, string(user.Role))
	if err != nil {
		return "", nil, fmt.Errorf("generate token: %w", err)
	}
	return token, user, nil
}

// Logout blacklists the token in Redis until it expires (24 h).
func (s *authService) Logout(ctx context.Context, token string) error {
	return s.redisClient.Set(ctx, "blacklist:"+token, "1", 24*time.Hour).Err()
}

func (s *authService) IsTokenBlacklisted(ctx context.Context, token string) (bool, error) {
	val, err := s.redisClient.Exists(ctx, "blacklist:"+token).Result()
	if err != nil {
		return false, err
	}
	return val > 0, nil
}

func (s *authService) GetUser(id string) (*model.User, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return user, nil
}

func (s *authService) ListUsers(page, limit int) ([]model.User, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return s.repo.FindAll(page, limit)
}
