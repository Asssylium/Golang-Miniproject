package main

import (
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/Asssylium/golang-capstone/internal/common/config"
	"github.com/Asssylium/golang-capstone/internal/common/jwt"
	"github.com/Asssylium/golang-capstone/internal/common/logger"
	"github.com/Asssylium/golang-capstone/internal/gateway/handlers"
	"github.com/Asssylium/golang-capstone/internal/gateway/middleware"
)

func main() {
	// Initialize logger
	log := logger.NewLogger()
	log.Info("Starting API Gateway...")

	// Load configuration
	cfg, err := config.LoadConfig("GATEWAY")
	if err != nil {
		log.Fatal("Failed to load configuration: %v", err)
	}

	// Initialize JWT manager
	jwtManager := jwt.NewJWTManager(
		cfg.JWT.Secret,
		cfg.JWT.AccessTokenExpiry,
		cfg.JWT.RefreshTokenExpiry,
	)

	// Initialize middleware
	authMiddleware := middleware.NewAuthMiddleware(jwtManager)

	// Initialize proxy handler
	proxyHandler := handlers.NewProxyHandler(
		cfg.Services.AuthServiceURL,
		cfg.Services.TeamServiceURL,
		cfg.Services.AssetServiceURL,
		cfg.Services.WorkerServiceURL,
	)

	// Setup router
	router := mux.NewRouter()

	// Apply CORS middleware
	router.Use(middleware.CORS)
	router.Use(middleware.Logging)

	// Public routes (no authentication required)
	publicRouter := router.PathPrefix("/api/v1/auth").Subrouter()
	publicRouter.PathPrefix("/register").HandlerFunc(proxyHandler.ProxyAuth)
	publicRouter.PathPrefix("/login").HandlerFunc(proxyHandler.ProxyAuth)
	publicRouter.PathPrefix("/refresh").HandlerFunc(proxyHandler.ProxyAuth)

	// Protected routes (authentication required)
	protectedRouter := router.PathPrefix("/api/v1").Subrouter()
	protectedRouter.Use(authMiddleware.Authenticate)

	// Auth service routes
	protectedRouter.PathPrefix("/auth").HandlerFunc(proxyHandler.ProxyAuth)

	// Team service routes
	protectedRouter.PathPrefix("/teams").HandlerFunc(proxyHandler.ProxyTeam)

	// Asset service routes
	protectedRouter.PathPrefix("/assets").HandlerFunc(proxyHandler.ProxyAsset)

	// Worker service routes
	protectedRouter.PathPrefix("/import-users").HandlerFunc(proxyHandler.ProxyWorker)
	protectedRouter.PathPrefix("/jobs").HandlerFunc(proxyHandler.ProxyWorker)

	// Health check
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}).Methods("GET")

	// Root endpoint
	router.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message":"Microservices API Gateway","version":"1.0.0","services":["auth","teams","assets","worker"]}`))
	}).Methods("GET")

	// Start server
	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	log.Info("API Gateway listening on %s", addr)
	log.Info("Proxying to:")
	log.Info("  - Auth Service: %s", cfg.Services.AuthServiceURL)
	log.Info("  - Team Service: %s", cfg.Services.TeamServiceURL)
	log.Info("  - Asset Service: %s", cfg.Services.AssetServiceURL)
	log.Info("  - Worker Service: %s", cfg.Services.WorkerServiceURL)

	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatal("Failed to start server: %v", err)
	}
}
