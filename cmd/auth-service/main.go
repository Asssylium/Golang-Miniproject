package main

import (
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/Asssylium/golang-capstone/internal/auth/handlers"
	"github.com/Asssylium/golang-capstone/internal/auth/repository"
	"github.com/Asssylium/golang-capstone/internal/auth/service"
	"github.com/Asssylium/golang-capstone/internal/common/config"
	"github.com/Asssylium/golang-capstone/internal/common/jwt"
	"github.com/Asssylium/golang-capstone/internal/common/logger"
	"github.com/Asssylium/golang-capstone/pkg/database"
	redisClient "github.com/Asssylium/golang-capstone/pkg/redis"
)

func main() {
	// Initialize logger
	log := logger.NewLogger()
	log.Info("Starting Auth Service...")

	// Load configuration
	cfg, err := config.LoadConfig("AUTH")
	if err != nil {
		log.Fatal("Failed to load configuration: %v", err)
	}

	// Connect to database
	dbConfig := database.Config{
		Host:     cfg.Database.Host,
		Port:     cfg.Database.Port,
		User:     cfg.Database.User,
		Password: cfg.Database.Password,
		DBName:   cfg.Database.DBName,
	}
	db, err := database.NewConnection(dbConfig)
	if err != nil {
		log.Fatal("Failed to connect to database: %v", err)
	}
	defer db.Close()
	log.Info("Connected to database successfully")

	// Connect to Redis
	redisConfig := redisClient.Config{
		Host:     cfg.Redis.Host,
		Port:     cfg.Redis.Port,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	}
	redis, err := redisClient.NewClient(redisConfig)
	if err != nil {
		log.Fatal("Failed to connect to Redis: %v", err)
	}
	defer redis.Close()
	log.Info("Connected to Redis successfully")

	// Initialize JWT manager
	jwtManager := jwt.NewJWTManager(
		cfg.JWT.Secret,
		cfg.JWT.AccessTokenExpiry,
		cfg.JWT.RefreshTokenExpiry,
	)

	// Initialize repository, service, and handler
	userRepo := repository.NewUserRepository(db)
	authService := service.NewAuthService(userRepo, jwtManager, redis)
	authHandler := handlers.NewAuthHandler(authService)

	// Setup router
	router := mux.NewRouter()
	
	// Public routes
	router.HandleFunc("/auth/register", authHandler.Register).Methods("POST")
	router.HandleFunc("/auth/login", authHandler.Login).Methods("POST")
	router.HandleFunc("/auth/refresh", authHandler.RefreshToken).Methods("POST")
	
	// Protected routes (require authentication in production - handled by API Gateway)
	router.HandleFunc("/auth/logout", authHandler.Logout).Methods("POST")
	router.HandleFunc("/auth/users", authHandler.ListUsers).Methods("GET")
	router.HandleFunc("/auth/users/{id}", authHandler.GetUser).Methods("GET")
	
	// Internal routes (for other services)
	router.HandleFunc("/auth/validate", authHandler.ValidateToken).Methods("POST")

	// Health check
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}).Methods("GET")

	// Start server
	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	log.Info("Auth Service listening on %s", addr)
	
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatal("Failed to start server: %v", err)
	}
}
