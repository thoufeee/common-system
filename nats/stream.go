package nats

import (
	"errors"
	"fmt"
	"log/slog"

	natsgo "github.com/nats-io/nats.go"
)

// for jet stream
func (c *Client) EnsureStream(
	cfg natsgo.StreamConfig,
	logger *slog.Logger,
) error {

	if cfg.Name == "" {
		return fmt.Errorf("stream name is required")
	}

	if len(cfg.Subjects) == 0 {
		return fmt.Errorf("stream subjects are required")
	}

	// Check whether the stream already exists
	info, err := c.JS.StreamInfo(cfg.Name)

	if err == nil && info != nil {
		logger.Info(
			"JetStream stream already exists",
			"stream", cfg.Name,
		)
		return nil
	}

	if err != nil && !errors.Is(err, natsgo.ErrStreamNotFound) {
		return fmt.Errorf("check stream: %w", err)
	}

	// Create the stream if it doesn't exist
	_, err = c.JS.AddStream(&cfg)
	if err != nil {
		return fmt.Errorf("create stream %s: %w", cfg.Name, err)
	}

	logger.Info(
		"JetStream stream created",
		"stream", cfg.Name,
		"subjects", cfg.Subjects,
	)

	return nil
}
