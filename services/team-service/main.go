package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"capstone/team-service/config"
	"capstone/team-service/internal/handler"
	"capstone/team-service/internal/middleware"
	"capstone/team-service/internal/model"
	"capstone/team-service/internal/repository"
	"capstone/team-service/internal/service"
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
	pkglogger.Init("team-service")
	logger := pkglogger.Log

	// ─── Database ──────────────────────────────────────────────────────────────
	db, err := gorm.Open(postgres.Open(cfg.DBDSN), &gorm.Config{})
	if err != nil {
		logger.Fatal("database connection failed", zap.Error(err))
	}
	if err := db.AutoMigrate(&model.Team{}, &model.TeamMember{}); err != nil {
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
	teamRepo := repository.NewTeamRepository(db)
	teamSvc := service.NewTeamService(teamRepo, pub, rdb)
	teamHandler := handler.NewTeamHandler(teamSvc)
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

	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok", "service": "team-service"}) })

	// Internal endpoint (no auth needed from asset-service if using internal network)
	r.GET("/internal/teams/manager-check", teamHandler.IsManagerOf)

	v1 := r.Group("/api/v1", authMW)
	{
		teams := v1.Group("/teams")
		{
			teams.GET("", teamHandler.ListTeams)
			teams.GET("/:id", teamHandler.GetTeam)
			// Manager-only routes
			teams.POST("", middleware.RequireRole("manager"), teamHandler.CreateTeam)
			teams.POST("/:id/members", middleware.RequireRole("manager"), teamHandler.AddMember)
			teams.DELETE("/:id/members/:userId", middleware.RequireRole("manager"), teamHandler.RemoveMember)
			teams.POST("/:id/managers", middleware.RequireRole("manager"), teamHandler.AddManager)
			teams.DELETE("/:id/managers/:userId", middleware.RequireRole("manager"), teamHandler.RemoveManager)
		}
	}

	// ─── Graceful shutdown ─────────────────────────────────────────────────────
	srv := &http.Server{Addr: fmt.Sprintf(":%s", cfg.Port), Handler: r}
	go func() {
		logger.Info("team-service listening", zap.String("port", cfg.Port))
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
	logger.Info("team-service stopped")
}
