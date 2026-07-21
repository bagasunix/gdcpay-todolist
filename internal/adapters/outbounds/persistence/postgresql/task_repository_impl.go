package postgresql

import (
	"context"
	"errors"

	"github.com/gofrs/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"gdcpay-todolist/internal/adapters/outbounds/persistence/models"
	"gdcpay-todolist/internal/domains/entities"
	"gdcpay-todolist/internal/domains/repositories"
	apperrors "gdcpay-todolist/shared/errors"
)

type taskRepository struct {
	db *gorm.DB
}

func (r *taskRepository) Create(ctx context.Context, task *entities.Task) error {
	model := models.TaskModelFromEntity(task)
	if err := dbFromContext(ctx, r.db).Create(model).Error; err != nil {
		return apperrors.ErrDatabase(err)
	}
	*task = *model.ToEntity()
	return nil
}

func (r *taskRepository) FindByID(ctx context.Context, id uuid.UUID) repositories.SingleResult[*entities.Task] {
	var model models.TaskModel
	err := dbFromContext(ctx, r.db).Where("id = ?", id).First(&model).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return repositories.SingleResult[*entities.Task]{Error: apperrors.ErrNotFound("task")}
		}
		return repositories.SingleResult[*entities.Task]{Error: apperrors.ErrDatabase(err)}
	}
	return repositories.SingleResult[*entities.Task]{Value: model.ToEntity()}
}

func (r *taskRepository) FindByIDForUpdate(ctx context.Context, id uuid.UUID) repositories.SingleResult[*entities.Task] {
	var model models.TaskModel
	err := dbFromContext(ctx, r.db).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&model).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return repositories.SingleResult[*entities.Task]{Error: apperrors.ErrNotFound("task")}
		}
		return repositories.SingleResult[*entities.Task]{Error: apperrors.ErrDatabase(err)}
	}
	return repositories.SingleResult[*entities.Task]{Value: model.ToEntity()}
}

func (r *taskRepository) FindAll(ctx context.Context, filter repositories.TaskFilter) repositories.SliceResult[*entities.Task] {
	q := dbFromContext(ctx, r.db).Model(&models.TaskModel{}).
		Where("owner_id = ? OR assignee_id = ?", filter.UserID, filter.UserID)

	if filter.Status != "" {
		q = q.Where("status = ?", filter.Status)
	}
	if filter.Search != "" {
		q = q.Where("title ILIKE ?", "%"+filter.Search+"%")
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return repositories.SliceResult[*entities.Task]{Error: apperrors.ErrDatabase(err)}
	}

	page, limit := filter.Page, filter.Limit
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	var ms []models.TaskModel
	if err := q.Order("created_at DESC").Offset((page - 1) * limit).Limit(limit).Find(&ms).Error; err != nil {
		return repositories.SliceResult[*entities.Task]{Error: apperrors.ErrDatabase(err)}
	}

	tasks := make([]*entities.Task, len(ms))
	for i := range ms {
		tasks[i] = ms[i].ToEntity()
	}

	return repositories.NewSliceResult(tasks, total, page, limit)
}

func (r *taskRepository) Update(ctx context.Context, task *entities.Task) error {
	model := models.TaskModelFromEntity(task)
	if err := dbFromContext(ctx, r.db).Save(model).Error; err != nil {
		return apperrors.ErrDatabase(err)
	}
	return nil
}

func (r *taskRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := dbFromContext(ctx, r.db).Where("id = ?", id).Delete(&models.TaskModel{}).Error; err != nil {
		return apperrors.ErrDatabase(err)
	}
	return nil
}

func NewTaskRepository(db *gorm.DB) repositories.TaskRepository {
	return &taskRepository{db: db}
}
