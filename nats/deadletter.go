package nats

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	natsgo "github.com/nats-io/nats.go"
)

// dead letter model
type DeadLetterEvent struct {
	Event      Event     `json:"event"`
	Reason     string    `json:"reason"`
	FailedAt   time.Time `json:"failed_at"`
	Source     string    `json:"source"`
	Deliveries uint64    `json:"deliveries"`
}

// dead letter queue method ///
func (c *Client) PublishDeadLetter(
	msg *natsgo.Msg,
	reason string,
	source string,
	logger *slog.Logger,
) error {

	var event Event

	if err := json.Unmarshal(msg.Data, &event); err != nil {
		return fmt.Errorf("decode original event: %w", err)
	}

	metadata, err := msg.Metadata()
	if err != nil {
		return fmt.Errorf("read message metadata: %w", err)
	}

	deadLetter := DeadLetterEvent{
		Event:      event,
		Reason:     reason,
		FailedAt:   time.Now().UTC(),
		Source:     source,
		Deliveries: metadata.NumDelivered,
	}

	data, err := json.Marshal(deadLetter)
	if err != nil {
		return fmt.Errorf("marshal dead-letter event: %w", err)
	}

	subject := "deadletter." + msg.Subject

	_, err = c.JS.Publish(
		subject,
		data,
		natsgo.MsgId(event.ID+"-deadletter"),
	)
	if err != nil {
		return fmt.Errorf("publish dead-letter event: %w", err)
	}

	logger.Error(
		"event moved to dead-letter subject",
		"event_id", event.ID,
		"original_subject", msg.Subject,
		"dead_letter_subject", subject,
		"deliveries", metadata.NumDelivered,
	)

	return nil
}
