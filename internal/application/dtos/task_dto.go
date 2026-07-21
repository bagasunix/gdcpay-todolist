package dtos

import (
	"time"

	"github.com/gofrs/uuid"
)

type CreateTaskInput struct {
	IdempotencyKey string
	UserID         uuid.UUID
	Title          string
	Description    string
}

type TaskOutput struct {
	ID          uuid.UUID  `json:"id"`
	OwnerID     uuid.UUID  `json:"owner_id"`
	AssigneeID  *uuid.UUID `json:"assignee_id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type ListTasksInput struct {
	UserID uuid.UUID
	Status string
	Search string
	Page   int
	Limit  int
}

type ListTasksOutput struct {
	Tasks      []TaskOutput
	Total      int64
	Page       int
	Limit      int
	TotalPages int
	HasNext    bool
	HasPrev    bool
}

type GetTaskInput struct {
	UserID uuid.UUID
	TaskID uuid.UUID
}

type UpdateTaskInput struct {
	UserID      uuid.UUID
	TaskID      uuid.UUID
	Title       string
	Description string
	Status      string
}

type DeleteTaskInput struct {
	UserID uuid.UUID
	TaskID uuid.UUID
}

type AssignTaskInput struct {
	ActorUserID   uuid.UUID
	TaskID        uuid.UUID
	NewAssigneeID uuid.UUID
}
