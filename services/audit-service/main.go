package main

import (
	"os"
	"os/signal"
	"syscall"

	"capstone/audit-service/config"
	"capstone/audit-service/internal/consumer"
	"capstone/audit-service/internal/model"
	"capstone/audit-service/internal/repository"
	pkglogger "capstone/pkg/logger"

	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg := config.Load()
	pkglogger.Init("audit-service")
	logger := pkglogger.Log

	// ─── Database ──────────────────────────────────────────────────────────────
	db, err := gorm.Open(postgres.Open(cfg.DBDSN), &gorm.Config{})
	if err != nil {
		logger.Fatal("database connection failed", zap.Error(err))
	}
	if err := db.AutoMigrate(&model.AuditLog{}); err != nil {
		logger.Fatal("auto-migrate failed", zap.Error(err))
	}
	logger.Info("database ready")

	// ─── Start consumers ───────────────────────────────────────────────────────
	auditRepo := repository.NewAuditRepository(db)
	consumer.StartConsumers(cfg.RabbitMQURL, auditRepo, logger)
	logger.Info("audit-service running – waiting for events")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("audit-service stopped")
}
