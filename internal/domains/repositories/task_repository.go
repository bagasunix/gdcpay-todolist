package repositories

import (
	"context"

	"github.com/gofrs/uuid"

	"gdcpay-todolist/internal/domains/entities"
)

type TaskFilter struct {
	UserID uuid.UUID
	Status string
	Search string
	Page   int
	Limit  int
}

type TaskRepository interface {
	Create(ctx context.Context, task *entities.Task) error
	FindByID(ctx context.Context, id uuid.UUID) SingleResult[*entities.Task]
	FindByIDForUpdate(ctx context.Context, id uuid.UUID) SingleResult[*entities.Task]
	FindAll(ctx context.Context, filter TaskFilter) SliceResult[*entities.Task]
	Update(ctx context.Context, task *entities.Task) error
	Delete(ctx context.Context, id uuid.UUID) error
}
