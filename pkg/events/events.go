// Package events defines RabbitMQ event types, a Publisher, and a Consumer
// used across all microservices for decoupled communication.
package events

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// ─── Topic constants ──────────────────────────────────────────────────────────

const (
	ExchangeTeamActivity = "team.activity"
	ExchangeAssetChanges = "asset.changes"
)

// ─── Event types ─────────────────────────────────────────────────────────────

const (
	// Team events
	EvtTeamCreated   = "TEAM_CREATED"
	EvtMemberAdded   = "MEMBER_ADDED"
	EvtMemberRemoved = "MEMBER_REMOVED"
	EvtManagerAdded  = "MANAGER_ADDED"
	EvtManagerRemoved = "MANAGER_REMOVED"

	// Asset events
	EvtFolderCreated = "FOLDER_CREATED"
	EvtFolderUpdated = "FOLDER_UPDATED"
	EvtFolderDeleted = "FOLDER_DELETED"
	EvtFolderShared  = "FOLDER_SHARED"
	EvtNoteCreated   = "NOTE_CREATED"
	EvtNoteUpdated   = "NOTE_UPDATED"
	EvtNoteDeleted   = "NOTE_DELETED"
	EvtNoteShared    = "NOTE_SHARED"
	EvtAccessRevoked = "ACCESS_REVOKED"
)

// Event is the canonical envelope sent over RabbitMQ.
type Event struct {
	Type      string      `json:"type"`
	Payload   interface{} `json:"payload"`
	Timestamp time.Time   `json:"timestamp"`
}

// Publisher wraps an AMQP channel for publishing events.
type Publisher struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

// NewPublisher dials RabbitMQ and declares the topic exchanges.
func NewPublisher(url string) (*Publisher, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("amqp dial: %w", err)
	}
	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("amqp channel: %w", err)
	}

	for _, ex := range []string{ExchangeTeamActivity, ExchangeAssetChanges} {
		if err := ch.ExchangeDeclare(ex, "fanout", true, false, false, false, nil); err != nil {
			return nil, fmt.Errorf("declare exchange %s: %w", ex, err)
		}
	}
	return &Publisher{conn: conn, channel: ch}, nil
}

// Publish serialises an Event and publishes it to the given exchange.
func (p *Publisher) Publish(ctx context.Context, exchange, evtType string, payload interface{}) error {
	evt := Event{Type: evtType, Payload: payload, Timestamp: time.Now()}
	body, err := json.Marshal(evt)
	if err != nil {
		return err
	}
	return p.channel.PublishWithContext(ctx, exchange, "", false, false,
		amqp.Publishing{ContentType: "application/json", Body: body})
}

// Close releases the AMQP connection.
func (p *Publisher) Close() {
	if p.channel != nil {
		p.channel.Close()
	}
	if p.conn != nil {
		p.conn.Close()
	}
}

// ─── Consumer ────────────────────────────────────────────────────────────────

// Consumer listens on a fanout exchange and calls Handler for each message.
type Consumer struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

// Handler is the callback type for incoming events.
type Handler func(evt Event) error

// NewConsumer connects and declares the exchange + ephemeral queue.
func NewConsumer(url, exchange string) (*Consumer, <-chan amqp.Delivery, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, nil, fmt.Errorf("amqp dial: %w", err)
	}
	ch, err := conn.Channel()
	if err != nil {
		return nil, nil, fmt.Errorf("amqp channel: %w", err)
	}
	if err := ch.ExchangeDeclare(exchange, "fanout", true, false, false, false, nil); err != nil {
		return nil, nil, err
	}
	q, err := ch.QueueDeclare("", false, true, true, false, nil)
	if err != nil {
		return nil, nil, err
	}
	if err := ch.QueueBind(q.Name, "", exchange, false, nil); err != nil {
		return nil, nil, err
	}
	msgs, err := ch.Consume(q.Name, "", true, false, false, false, nil)
	if err != nil {
		return nil, nil, err
	}
	return &Consumer{conn: conn, channel: ch}, msgs, nil
}

// Close releases AMQP resources.
func (c *Consumer) Close() {
	if c.channel != nil {
		c.channel.Close()
	}
	if c.conn != nil {
		c.conn.Close()
	}
}

// Decode unmarshals an AMQP delivery body into an Event.
func Decode(body []byte) (Event, error) {
	var e Event
	return e, json.Unmarshal(body, &e)
}
