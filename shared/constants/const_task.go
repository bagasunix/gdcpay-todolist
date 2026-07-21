package constants

import "time"

const (
	IdempotencyPrefix = "idem:"
	IdempotencyTTL    = 24 * time.Hour

	TaskTypeTaskLog = "task_log:create"
	QueueTaskLog    = "task_log"
)
