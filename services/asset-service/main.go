package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"capstone/asset-service/config"
	"capstone/asset-service/internal/handler"
	"capstone/asset-service/internal/middleware"
	"capstone/asset-service/internal/model"
	"capstone/asset-service/internal/repository"
	"capstone/asset-service/internal/service"
	"capstone/pkg/events"
	pkglogger "capstone/pkg/logger"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg := config.Load()
	pkglogger.Init("asset-service")
	logger := pkglogger.Log

	// ─── Database ──────────────────────────────────────────────────────────────
	db, err := gorm.Open(postgres.Open(cfg.DBDSN), &gorm.Config{})
	if err != nil {
		logger.Fatal("database connection failed", zap.Error(err))
	}
	if err := db.AutoMigrate(&model.Folder{}, &model.Note{}, &model.AssetPermission{}); err != nil {
		logger.Fatal("auto-migrate failed", zap.Error(err))
	}

	// ─── Redis ─────────────────────────────────────────────────────────────────
	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr, Password: cfg.RedisPassword})

	// ─── RabbitMQ ──────────────────────────────────────────────────────────────
	pub, err := events.NewPublisher(cfg.RabbitMQURL)
	if err != nil {
		logger.Warn("RabbitMQ unavailable – events disabled", zap.Error(err))
		pub = nil
	}

	// ─── DI ────────────────────────────────────────────────────────────────────
	folderRepo := repository.NewFolderRepository(db)
	noteRepo := repository.NewNoteRepository(db)
	permRepo := repository.NewPermissionRepository(db)
	assetSvc := service.NewAssetService(folderRepo, noteRepo, permRepo, pub, rdb, cfg.TeamServiceURL)
	assetHandler := handler.NewAssetHandler(assetSvc)
	authMW := middleware.Auth(cfg.JWTSecret)

	// ─── Router ────────────────────────────────────────────────────────────────
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(func(c *gin.Context) {
		start := time.Now()
		c.Next()
		logger.Info("request",
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("latency", time.Since(start)),
		)
	})

	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok", "service": "asset-service"}) })

	v1 := r.Group("/api/v1", authMW)
	{
		folders := v1.Group("/folders")
		{
			folders.POST("", assetHandler.CreateFolder)
			folders.GET("", assetHandler.ListFolders)
			folders.GET("/:id", assetHandler.GetFolder)
			folders.PUT("/:id", assetHandler.UpdateFolder)
			folders.DELETE("/:id", assetHandler.DeleteFolder)
			folders.POST("/:id/share", assetHandler.ShareFolder)
			folders.DELETE("/:id/share/:userId", assetHandler.RevokeFolder)
			folders.GET("/:id/notes", assetHandler.ListNotes)
			folders.POST("/:id/notes", assetHandler.CreateNote)
		}
		notes := v1.Group("/notes")
		{
			notes.GET("/:id", assetHandler.GetNote)
			notes.PUT("/:id", assetHandler.UpdateNote)
			notes.DELETE("/:id", assetHandler.DeleteNote)
			notes.POST("/:id/share", assetHandler.ShareNote)
			notes.DELETE("/:id/share/:userId", assetHandler.RevokeNote)
		}
	}

	// ─── Graceful shutdown ─────────────────────────────────────────────────────
	srv := &http.Server{Addr: fmt.Sprintf(":%s", cfg.Port), Handler: r}
	go func() {
		logger.Info("asset-service listening", zap.String("port", cfg.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if pub != nil {
		pub.Close()
	}
	_ = srv.Shutdown(ctx)
	logger.Info("asset-service stopped")
}
