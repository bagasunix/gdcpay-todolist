package postgresql

import (
	"context"
	"errors"

	"github.com/gofrs/uuid"
	"gorm.io/gorm"

	"gdcpay-todolist/internal/adapters/outbounds/persistence/models"
	"gdcpay-todolist/internal/domains/entities"
	"gdcpay-todolist/internal/domains/repositories"
	apperrors "gdcpay-todolist/shared/errors"
)

type teamRepository struct {
	db *gorm.DB
}

func (r *teamRepository) FindByID(ctx context.Context, id uuid.UUID) repositories.SingleResult[*entities.Team] {
	var model models.TeamModel
	err := dbFromContext(ctx, r.db).Where("id = ?", id).First(&model).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return repositories.SingleResult[*entities.Team]{Error: apperrors.ErrNotFound("team")}
		}
		return repositories.SingleResult[*entities.Team]{Error: apperrors.ErrDatabase(err)}
	}
	return repositories.SingleResult[*entities.Team]{Value: model.ToEntity()}
}

func NewTeamRepository(db *gorm.DB) repositories.TeamRepository {
	return &teamRepository{db: db}
}
