package nats

import (
	"fmt"
	"time"
)

// config model
type Config struct {
	URL            string
	ClientName     string
	ConnectTimeout time.Duration
	ReconnectWait  time.Duration
	MaxReconnects  int
}

func (c Config) Validate() error {
	if c.URL == "" {
		return fmt.Errorf("NATS URL is required")
	}

	if c.ClientName == "" {
		return fmt.Errorf("NATS client name is required")
	}

	if c.ConnectTimeout < 0 {
		return fmt.Errorf("NATS connect timeout cannot be negative")
	}

	if c.ReconnectWait < 0 {
		return fmt.Errorf("NATS reconnect wait cannot be negative")
	}

	if c.MaxReconnects < -1 {
		return fmt.Errorf("NATS max reconnects must be -1 or greater")
	}

	return nil
}
