package repositories

import (
	"context"

	"gdcpay-todolist/internal/domains/entities"
)

type TaskLogRepository interface {
	Create(ctx context.Context, taskLog *entities.TaskLog) error
}
