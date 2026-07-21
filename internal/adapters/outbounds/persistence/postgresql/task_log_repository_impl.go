package postgresql

import (
	"context"

	"gorm.io/gorm"

	"gdcpay-todolist/internal/adapters/outbounds/persistence/models"
	"gdcpay-todolist/internal/domains/entities"
	"gdcpay-todolist/internal/domains/repositories"
	apperrors "gdcpay-todolist/shared/errors"
)

type taskLogRepository struct {
	db *gorm.DB
}

func (r *taskLogRepository) Create(ctx context.Context, taskLog *entities.TaskLog) error {
	model := models.TaskLogModelFromEntity(taskLog)
	if err := dbFromContext(ctx, r.db).Create(model).Error; err != nil {
		return apperrors.ErrDatabase(err)
	}
	return nil
}

func NewTaskLogRepository(db *gorm.DB) repositories.TaskLogRepository {
	return &taskLogRepository{db: db}
}
