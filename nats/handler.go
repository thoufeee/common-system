package nats

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	natsgo "github.com/nats-io/nats.go"
)

type EventHandler func(context.Context, Event) error

// handler for consuming data
func (c *Client) Consume(
	ctx context.Context,
	cfg ConsumerConfig,
	handler EventHandler,
	logger *slog.Logger,
) error {

	if handler == nil {
		return fmt.Errorf("event handler is required")
	}

	sub, err := c.JS.PullSubscribe(
		cfg.Subject,
		cfg.Durable,
		natsgo.BindStream(cfg.Stream),
	)
	if err != nil {
		return fmt.Errorf("subscribe to %s: %w", cfg.Subject, err)
	}

	defer func() {
		if err := sub.Unsubscribe(); err != nil {
			logger.Error("failed to unsubscribe", "error", err)
		}
	}()

	logger.Info(
		"started consuming events",
		"stream", cfg.Stream,
		"durable", cfg.Durable,
		"subject", cfg.Subject,
	)

	for {
		select {
		case <-ctx.Done():
			logger.Info("stopping event consumer")
			return nil
		default:
		}

		messages, err := sub.Fetch(
			10,
			natsgo.MaxWait(2*time.Second),
		)

		if err != nil {
			if err == natsgo.ErrTimeout {
				continue
			}

			logger.Error("failed to fetch messages", "error", err)
			return fmt.Errorf("fetch messages: %w", err)
		}

		for _, msg := range messages {
			if err := processMessage(c, ctx, msg, handler, cfg, logger); err != nil {
				logger.Error(
					"event processing failed",
					"subject", msg.Subject,
					"error", err,
				)
			}
		}
	}
}

// processing helper

func processMessage(
	c *Client,
	ctx context.Context,
	msg *natsgo.Msg,
	handler EventHandler,
	cfg ConsumerConfig,
	logger *slog.Logger,
) error {

	var event Event

	// Decode event
	if err := json.Unmarshal(msg.Data, &event); err != nil {
		_ = msg.Term()
		return fmt.Errorf("decode event: %w", err)
	}

	// Validate event metadata
	if err := event.Validate(); err != nil {
		if termErr := msg.Term(); termErr != nil {
			return fmt.Errorf(
				"invalid event: %w; terminate message: %v",
				err,
				termErr,
			)
		}

		return fmt.Errorf("invalid event: %w", err)
	}

	if cfg.Store == nil {
		return fmt.Errorf("idempotency store is required")
	}

	// Execute business logic through the idempotency store
	processErr := cfg.Store.ProcessOnce(
		ctx,
		event.ID,
		func(ctx context.Context) error {
			return handler(ctx, event)
		},
	)

	// Handle processing failure
	if processErr != nil {

		metadata, metaErr := msg.Metadata()
		if metaErr != nil {
			return fmt.Errorf("read delivery metadata: %w", metaErr)
		}

		maxDeliver := cfg.MaxDeliver
		if maxDeliver <= 0 {
			maxDeliver = 5
		}

		// Check maximum delivery attempts
		if metadata.NumDelivered >= uint64(maxDeliver) {

			if err := c.PublishDeadLetter(
				msg,
				processErr.Error(),
				cfg.Source,
				logger,
			); err != nil {
				return fmt.Errorf("publish dead letter: %w", err)
			}

			if err := msg.Ack(); err != nil {
				return fmt.Errorf(
					"acknowledge dead-lettered message: %w",
					err,
				)
			}

			return fmt.Errorf(
				"event moved to dead letter after %d attempts",
				metadata.NumDelivered,
			)
		}

		// Retry failed processing
		retryDelay := cfg.RetryDelay
		if retryDelay <= 0 {
			retryDelay = 5 * time.Second
		}

		if err := msg.NakWithDelay(retryDelay); err != nil {
			return fmt.Errorf("negative acknowledgement: %w", err)
		}

		return fmt.Errorf("event processing failed: %w", processErr)
	}

	// Acknowledge only after successful processing
	if err := msg.Ack(); err != nil {
		return fmt.Errorf("acknowledge event: %w", err)
	}

	logger.Info(
		"event processed successfully",
		"event_id", event.ID,
		"event_type", event.Type,
	)

	return nil
}
