package entities

import (
	"time"

	"github.com/gofrs/uuid"
)

type User struct {
	ID           uuid.UUID
	TeamID       uuid.UUID
	Name         string
	Email        string
	PasswordHash string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
