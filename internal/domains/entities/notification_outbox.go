package entities

import (
	"time"

	"github.com/gofrs/uuid"
)

type OutboxStatus string

const (
	OutboxStatusPending OutboxStatus = "pending"
	OutboxStatusDone    OutboxStatus = "done"
	OutboxStatusFailed  OutboxStatus = "failed"
)

type NotificationOutbox struct {
	ID              uuid.UUID
	TaskID          uuid.UUID
	RecipientUserID uuid.UUID
	Message         string
	Status          OutboxStatus
	ErrorMessage    string
	CreatedAt       time.Time
	ProcessedAt     *time.Time
}
