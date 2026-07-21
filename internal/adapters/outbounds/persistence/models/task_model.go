package models

import (
	"time"

	"github.com/gofrs/uuid"

	"gdcpay-todolist/internal/domains/entities"
)

type TaskModel struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	OwnerID     uuid.UUID  `gorm:"type:uuid;not null"`
	AssigneeID  *uuid.UUID `gorm:"type:uuid"`
	Title       string     `gorm:"not null;size:255"`
	Description string     `gorm:"not null"`
	Status      string     `gorm:"not null;size:20"`
	CreatedAt   time.Time  `gorm:"autoCreateTime"`
	UpdatedAt   time.Time  `gorm:"autoUpdateTime"`
}

func (TaskModel) TableName() string { return "tasks" }

func (m *TaskModel) ToEntity() *entities.Task {
	return &entities.Task{
		ID: m.ID, OwnerID: m.OwnerID, AssigneeID: m.AssigneeID,
		Title: m.Title, Description: m.Description, Status: entities.TaskStatus(m.Status),
		CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt,
	}
}

func TaskModelFromEntity(e *entities.Task) *TaskModel {
	return &TaskModel{
		ID: e.ID, OwnerID: e.OwnerID, AssigneeID: e.AssigneeID,
		Title: e.Title, Description: e.Description, Status: string(e.Status),
		CreatedAt: e.CreatedAt, UpdatedAt: e.UpdatedAt,
	}
}
