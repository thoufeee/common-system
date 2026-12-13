package nats

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	natsgo "github.com/nats-io/nats.go"
)

// creating nats publisher
func (c *Client) Publish(
	subject string,
	eventType string,
	source string,
	correlationID string,
	payload any,
	logger *slog.Logger,
) error {

	if subject == "" {
		return fmt.Errorf("NATS subject is required")
	}

	if eventType == "" {
		return fmt.Errorf("event type is required")
	}

	if source == "" {
		return fmt.Errorf("event source is required")
	}

	event := Event{
		ID:            uuid.NewString(),
		Type:          eventType,
		Version:       1,
		Source:        source,
		CorrelationID: correlationID,
		OccurredAt:    time.Now().UTC(),
		Payload:       payload,
	}

	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}

	_, err = c.JS.Publish(subject, data,
		natsgo.MsgId(event.ID),
	)

	if err != nil {
		logger.Error(
			"failed to publish event",
			"subject", subject,
			"event_id", event.ID,
			"error", err,
		)
		return fmt.Errorf("publish event: %w", err)
	}

	logger.Info(
		"event published successfully",
		"subject", subject,
		"event_type", event.Type,
		"event_id", event.ID,
		"source", event.Source,
	)

	return nil
}

// outbox pattern to publish
func (c *Client) PublishEvent(event Event) error {
	if c == nil || c.JS == nil {
		return fmt.Errorf("NATS JetStream client is not initialized")
	}

	if err := event.Validate(); err != nil {
		return fmt.Errorf("invalid event: %w", err)
	}

	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	_, err = c.JS.Publish(
		event.Type,
		data,
		natsgo.MsgId(event.ID),
	)
	if err != nil {
		return fmt.Errorf("failed to publish event: %w", err)
	}

	return nil
}
