package constants

import "time"

const (
	IdempotencyPrefix  = "idem:"
	IdempotencyLockTTL = 10 * time.Second
	IdempotencyWindow  = 24 * time.Hour
)
