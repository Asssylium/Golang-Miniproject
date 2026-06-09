package main

import (
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/Asssylium/golang-capstone/internal/common/config"
	"github.com/Asssylium/golang-capstone/internal/common/logger"
	"github.com/Asssylium/golang-capstone/internal/worker/handlers"
	"github.com/Asssylium/golang-capstone/internal/worker/processor"
	redisClient "github.com/Asssylium/golang-capstone/pkg/redis"
)

func main() {
	// Initialize logger
	log := logger.NewLogger()
	log.Info("Starting Worker Service...")

	// Load configuration
	cfg, err := config.LoadConfig("WORKER")
	if err != nil {
		log.Fatal("Failed to load configuration: %v", err)
	}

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

	// Initialize processor and handler
	importProcessor := processor.NewImportProcessor(redis, cfg.Services.AuthServiceURL)
	workerHandler := handlers.NewWorkerHandler(importProcessor)

	// Setup router
	router := mux.NewRouter()

	// Import routes
	router.HandleFunc("/import-users", workerHandler.ImportUsers).Methods("POST")
	router.HandleFunc("/jobs/{jobId}", workerHandler.GetJobStatus).Methods("GET")

	// Health check
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}).Methods("GET")

	// Start server
	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	log.Info("Worker Service listening on %s", addr)

	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatal("Failed to start server: %v", err)
	}
}
