package entities

import (
	"time"

	"github.com/gofrs/uuid"
)

type TaskLog struct {
	ID             uuid.UUID
	TaskID         uuid.UUID
	ActorUserID    uuid.UUID
	FromAssigneeID *uuid.UUID
	ToAssigneeID   *uuid.UUID
	CreatedAt      time.Time
}
