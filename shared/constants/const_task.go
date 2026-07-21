package constants

import "time"

const (
	IdempotencyLockPrefix = "idem:lock:"
	IdempotencyLockTTL    = 10 * time.Second
	IdempotencyWindow     = 24 * time.Hour

	TaskTypeNotification = "notification:send"
	QueueNotification    = "notification"
)
