package constants

import "time"

const (
	IdempotencyLockTTL = 10 * time.Second
	IdempotencyWindow  = 24 * time.Hour

	IdempotencyLockKeyPrefix     = "gdcpay-todolist:idempotency:lock:"
	IdempotencyResponseKeyPrefix = "gdcpay-todolist:idempotency:response:"
)
