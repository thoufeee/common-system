package nats

import (
	"fmt"
	"log/slog"

	natsgo "github.com/nats-io/nats.go"
)

type Client struct {
	Conn *natsgo.Conn
	JS   natsgo.JetStreamContext
}

// to create new client
func NewClient(
	cfg Config,
	logger *slog.Logger,
) (*Client, error) {

	logger.Info("connecting to NATS",
		"server", cfg.URL,
		"client", cfg.ClientName,
	)

	if err := cfg.Validate(); err != nil {
		logger.Warn("nats not connected validation error", "erro", err)
		return nil, err
	}

	conn, err := natsgo.Connect(
		cfg.URL,

		natsgo.Name(cfg.ClientName),

		natsgo.Timeout(cfg.ConnectTimeout),

		natsgo.MaxReconnects(cfg.MaxReconnects),

		natsgo.ReconnectWait(cfg.ReconnectWait),

		natsgo.DisconnectErrHandler(
			func(nc *natsgo.Conn, err error) {
				logger.Warn("NATS disconnected",
					"error", err,
				)
			},
		),

		natsgo.ReconnectHandler(
			func(nc *natsgo.Conn) {
				logger.Info("NATS reconnected",
					"server", nc.ConnectedUrl(),
				)
			},
		),

		natsgo.ClosedHandler(
			func(nc *natsgo.Conn) {
				logger.Warn("NATS connection closed")
			},
		),
	)

	if err != nil {
		logger.Error("NATS connection failed", "error", err)
		return nil, fmt.Errorf("connect to NATS: %w", err)
	}

	// Initialize JetStream.
	js, err := conn.JetStream()
	if err != nil {
		conn.Close()

		logger.Error("JetStream initialization failed",
			"error", err,
		)

		return nil, fmt.Errorf("initialize JetStream: %w", err)
	}

	logger.Info("NATS connected successfully",
		"client", cfg.ClientName,
	)

	return &Client{
		Conn: conn,
		JS:   js,
	}, nil
}

// Health checks whether the NATS connection is active
func (c *Client) Health() bool {
	if c.Conn == nil {
		return false
	}

	return c.Conn.IsConnected() && !c.Conn.IsClosed()
}

// Close gracefully drains the NATS connection
func (c *Client) Close() error {
	if c.Conn == nil || c.Conn.IsClosed() {
		return nil
	}

	return c.Conn.Drain()
}
