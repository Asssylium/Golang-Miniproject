package main

import (
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/Asssylium/golang-capstone/internal/common/config"
	"github.com/Asssylium/golang-capstone/internal/common/logger"
	"github.com/Asssylium/golang-capstone/internal/team/handlers"
	"github.com/Asssylium/golang-capstone/internal/team/repository"
	"github.com/Asssylium/golang-capstone/internal/team/service"
	"github.com/Asssylium/golang-capstone/pkg/database"
)

func main() {
	// Initialize logger
	log := logger.NewLogger()
	log.Info("Starting Team Service...")

	// Load configuration
	cfg, err := config.LoadConfig("TEAM")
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

	// Initialize repository, service, and handler
	teamRepo := repository.NewTeamRepository(db)
	teamService := service.NewTeamService(teamRepo, cfg.Services.AuthServiceURL)
	teamHandler := handlers.NewTeamHandler(teamService)

	// Setup router
	router := mux.NewRouter()

	// Team routes (all require authentication via API Gateway)
	router.HandleFunc("/teams", teamHandler.CreateTeam).Methods("POST")
	router.HandleFunc("/teams", teamHandler.GetUserTeams).Methods("GET")
	router.HandleFunc("/teams/{id}", teamHandler.GetTeam).Methods("GET")

	// Manager management
	router.HandleFunc("/teams/{id}/managers", teamHandler.AddManager).Methods("POST")
	router.HandleFunc("/teams/{id}/managers/{userId}", teamHandler.RemoveManager).Methods("DELETE")

	// Member management
	router.HandleFunc("/teams/{id}/members", teamHandler.AddMember).Methods("POST")
	router.HandleFunc("/teams/{id}/members/{userId}", teamHandler.RemoveMember).Methods("DELETE")

	// Health check
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}).Methods("GET")

	// Start server
	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	log.Info("Team Service listening on %s", addr)

	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatal("Failed to start server: %v", err)
	}
}
