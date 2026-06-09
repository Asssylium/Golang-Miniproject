package main

import (
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/Asssylium/golang-capstone/internal/asset/handlers"
	"github.com/Asssylium/golang-capstone/internal/asset/repository"
	"github.com/Asssylium/golang-capstone/internal/asset/service"
	"github.com/Asssylium/golang-capstone/internal/common/config"
	"github.com/Asssylium/golang-capstone/internal/common/logger"
	"github.com/Asssylium/golang-capstone/pkg/database"
)

func main() {
	// Initialize logger
	log := logger.NewLogger()
	log.Info("Starting Asset Service...")

	// Load configuration
	cfg, err := config.LoadConfig("ASSET")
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
	assetRepo := repository.NewAssetRepository(db)
	assetService := service.NewAssetService(assetRepo, cfg.Services.AuthServiceURL, cfg.Services.TeamServiceURL)
	assetHandler := handlers.NewAssetHandler(assetService)

	// Setup router
	router := mux.NewRouter()

	// Folder routes
	router.HandleFunc("/assets/folders", assetHandler.CreateFolder).Methods("POST")
	router.HandleFunc("/assets/folders", assetHandler.ListFolders).Methods("GET")
	router.HandleFunc("/assets/folders/{id}", assetHandler.GetFolder).Methods("GET")
	router.HandleFunc("/assets/folders/{id}", assetHandler.UpdateFolder).Methods("PUT")
	router.HandleFunc("/assets/folders/{id}", assetHandler.DeleteFolder).Methods("DELETE")

	// Note routes
	router.HandleFunc("/assets/notes", assetHandler.CreateNote).Methods("POST")
	router.HandleFunc("/assets/notes/{id}", assetHandler.GetNote).Methods("GET")
	router.HandleFunc("/assets/notes/{id}", assetHandler.UpdateNote).Methods("PUT")
	router.HandleFunc("/assets/notes/{id}", assetHandler.DeleteNote).Methods("DELETE")

	// Sharing routes
	router.HandleFunc("/assets/share", assetHandler.ShareResource).Methods("POST")
	router.HandleFunc("/assets/share/{permissionId}", assetHandler.RevokeAccess).Methods("DELETE")
	router.HandleFunc("/assets/shared-with-me", assetHandler.GetSharedWithMe).Methods("GET")

	// Health check
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}).Methods("GET")

	// Start server
	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	log.Info("Asset Service listening on %s", addr)

	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatal("Failed to start server: %v", err)
	}
}
