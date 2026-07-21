package models

import (
	"time"

	"github.com/gofrs/uuid"

	"gdcpay-todolist/internal/domains/entities"
)

type TaskLogModel struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TaskID         uuid.UUID  `gorm:"type:uuid;not null"`
	ActorUserID    uuid.UUID  `gorm:"type:uuid;not null"`
	FromAssigneeID *uuid.UUID `gorm:"type:uuid"`
	ToAssigneeID   *uuid.UUID `gorm:"type:uuid"`
	CreatedAt      time.Time  `gorm:"autoCreateTime"`
}

func (TaskLogModel) TableName() string { return "task_logs" }

func (m *TaskLogModel) ToEntity() *entities.TaskLog {
	return &entities.TaskLog{
		ID: m.ID, TaskID: m.TaskID, ActorUserID: m.ActorUserID,
		FromAssigneeID: m.FromAssigneeID, ToAssigneeID: m.ToAssigneeID, CreatedAt: m.CreatedAt,
	}
}

func TaskLogModelFromEntity(e *entities.TaskLog) *TaskLogModel {
	return &TaskLogModel{
		ID: e.ID, TaskID: e.TaskID, ActorUserID: e.ActorUserID,
		FromAssigneeID: e.FromAssigneeID, ToAssigneeID: e.ToAssigneeID, CreatedAt: e.CreatedAt,
	}
}
