package nats

import (
	"errors"
	"fmt"
	"log/slog"
	"time"

	natsgo "github.com/nats-io/nats.go"
)

// consumer model
type ConsumerConfig struct {
	Stream        string
	Durable       string
	Subject       string
	MaxDeliver    int
	AckWait       time.Duration
	MaxAckPending int
	Source        string
	RetryDelay    time.Duration

	// store for tracking event id
	Store IdempotencyStore
}

// creating consumer

func (c *Client) CreateConsumer(
	cfg ConsumerConfig,
	logger *slog.Logger,
) error {

	if cfg.Stream == "" || cfg.Durable == "" || cfg.Subject == "" {
		return fmt.Errorf("stream, durable name and subject are required")
	}

	if cfg.MaxDeliver <= 0 {
		cfg.MaxDeliver = 5
	}

	if cfg.AckWait <= 0 {
		cfg.AckWait = 30 * time.Second
	}

	if cfg.MaxAckPending <= 0 {
		cfg.MaxAckPending = 100
	}

	// Check whether the durable consumer already exists
	_, err := c.JS.ConsumerInfo(cfg.Stream, cfg.Durable)

	if err == nil {
		logger.Info(
			"JetStream consumer already exists",
			"stream", cfg.Stream,
			"durable", cfg.Durable,
		)
		return nil
	}

	if !errors.Is(err, natsgo.ErrConsumerNotFound) {
		return fmt.Errorf("check consumer: %w", err)
	}

	// Create consumer if it doesn't exist
	_, err = c.JS.AddConsumer(cfg.Stream, &natsgo.ConsumerConfig{
		Durable:       cfg.Durable,
		FilterSubject: cfg.Subject,
		AckPolicy:     natsgo.AckExplicitPolicy,
		DeliverPolicy: natsgo.DeliverAllPolicy,
		AckWait:       cfg.AckWait,
		MaxDeliver:    cfg.MaxDeliver,
		MaxAckPending: cfg.MaxAckPending,
	})

	if err != nil {
		return fmt.Errorf("create consumer %s: %w", cfg.Durable, err)
	}

	logger.Info(
		"JetStream consumer created",
		"stream", cfg.Stream,
		"durable", cfg.Durable,
		"subject", cfg.Subject,
	)

	return nil
}
