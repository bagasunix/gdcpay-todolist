package constants

import "time"

const (
	IdempotencyLockTTL = 10 * time.Second
	IdempotencyWindow  = 24 * time.Hour

	IdempotencyLockKeyPrefix     = "idemp:lock:"
	IdempotencyResponseKeyPrefix = "idemp:response:"
)
