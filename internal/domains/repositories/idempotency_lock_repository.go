package repositories

import (
	"context"
	"time"
)

type IdempotencyRepository interface {
	TryLock(ctx context.Context, key string, ttl time.Duration) (bool, error)
	Unlock(ctx context.Context, key string) error
	Lookup(ctx context.Context, key string) ([]byte, int, bool, error)
	Cache(ctx context.Context, key string, statusCode int, body []byte, ttl time.Duration) error
}
