// Package consumer implements RabbitMQ listeners for team.activity and asset.changes.
// Each consumer runs in its own goroutine and writes received events to the audit DB.
package consumer

import (
	"encoding/json"

	"capstone/audit-service/internal/model"
	"capstone/audit-service/internal/repository"
	"capstone/pkg/events"

	amqp "github.com/rabbitmq/amqp091-go"
	"go.uber.org/zap"
)

// StartConsumers launches one goroutine per exchange and blocks until the
// deliveries channel is closed (i.e., the RabbitMQ connection drops).
func StartConsumers(rabbitURL string, repo repository.AuditRepository, logger *zap.Logger) {
	exchanges := []string{events.ExchangeTeamActivity, events.ExchangeAssetChanges}
	for _, ex := range exchanges {
		go consumeExchange(rabbitURL, ex, repo, logger)
	}
}

func consumeExchange(rabbitURL, exchange string, repo repository.AuditRepository, logger *zap.Logger) {
	_, msgs, err := events.NewConsumer(rabbitURL, exchange)
	if err != nil {
		logger.Error("failed to start consumer", zap.String("exchange", exchange), zap.Error(err))
		return
	}
	logger.Info("consumer started", zap.String("exchange", exchange))

	for d := range msgs {
		handle(d, exchange, repo, logger)
	}
	logger.Warn("consumer stopped", zap.String("exchange", exchange))
}

func handle(d amqp.Delivery, exchange string, repo repository.AuditRepository, logger *zap.Logger) {
	evt, err := events.Decode(d.Body)
	if err != nil {
		logger.Error("failed to decode event", zap.Error(err))
		return
	}

	payloadBytes, _ := json.Marshal(evt.Payload)
	log := &model.AuditLog{
		Exchange:  exchange,
		EventType: evt.Type,
		Payload:   json.RawMessage(payloadBytes),
	}
	if err := repo.Save(log); err != nil {
		logger.Error("failed to save audit log", zap.Error(err), zap.String("event_type", evt.Type))
		return
	}
	logger.Info("audit log saved", zap.String("event_type", evt.Type), zap.String("exchange", exchange))
}
