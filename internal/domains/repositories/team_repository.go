package repositories

import (
	"context"

	"github.com/gofrs/uuid"

	"gdcpay-todolist/internal/domains/entities"
)

type TeamRepository interface {
	FindByID(ctx context.Context, id uuid.UUID) SingleResult[*entities.Team]
}
