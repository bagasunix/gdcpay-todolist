package repositories

import (
	"context"

	"github.com/gofrs/uuid"

	"gdcpay-todolist/internal/domains/entities"
)

type UserRepository interface {
	Create(ctx context.Context, user *entities.User) error
	FindByEmail(ctx context.Context, email string) SingleResult[*entities.User]
	FindByID(ctx context.Context, id uuid.UUID) SingleResult[*entities.User]
}
