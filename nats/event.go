package nats

import (
	"fmt"
	"time"
)

// event model
type Event struct {
	ID            string    `json:"id"`
	Type          string    `json:"type"`
	Version       int       `json:"version"`
	Source        string    `json:"source"`
	CorrelationID string    `json:"correlation_id,omitempty"`
	OccurredAt    time.Time `json:"occurred_at"`
	Payload       any       `json:"payload"`
}

// event validater
func (e Event) Validate() error {
	if e.ID == "" {
		return fmt.Errorf("event ID is required")
	}

	if e.Type == "" {
		return fmt.Errorf("event type is required")
	}

	if e.Version <= 0 {
		return fmt.Errorf("event version must be greater than zero")
	}

	if e.Source == "" {
		return fmt.Errorf("event source is required")
	}

	if e.OccurredAt.IsZero() {
		return fmt.Errorf("event occurred_at is required")
	}

	if e.Payload == nil {
		return fmt.Errorf("event payload is required")
	}

	return nil
}
