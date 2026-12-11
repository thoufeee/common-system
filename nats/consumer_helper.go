package nats

import (
	"context"
	"log/slog"
)

// consumer helper to start
func (c *Client) StartConsumer(
	ctx context.Context,
	cfg ConsumerConfig,
	handler EventHandler,
	logger *slog.Logger,
) <-chan error {

	errCh := make(chan error, 1)

	go func() {
		defer close(errCh)

		if err := c.CreateConsumer(cfg, logger); err != nil {
			errCh <- err
			return
		}

		err := c.Consume(ctx, cfg, handler, logger)

		if err != nil {
			errCh <- err
		}
	}()

	return errCh
}
