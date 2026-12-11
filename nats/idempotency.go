package nats

import (
	"context"
)

// idempotency store to check each event ID

type IdempotencyStore interface {
	ProcessOnce(
		ctx context.Context,
		eventID string,
		process func(context.Context) error,
	) error
}
