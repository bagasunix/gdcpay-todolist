package entities

import (
	"time"

	"github.com/gofrs/uuid"
)

type IdempotencyKey struct {
	ID             uuid.UUID
	IdempotencyKey string
	UserID         uuid.UUID
	ResponseStatus int
	ResponseBody   []byte
	CreatedAt      time.Time
	ExpiresAt      time.Time
}
