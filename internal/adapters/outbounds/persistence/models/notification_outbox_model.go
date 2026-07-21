package models

import (
	"time"

	"github.com/gofrs/uuid"

	"gdcpay-todolist/internal/domains/entities"
)

type NotificationOutboxModel struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TaskID          uuid.UUID  `gorm:"type:uuid;not null"`
	RecipientUserID uuid.UUID  `gorm:"type:uuid;not null"`
	Message         string     `gorm:"not null"`
	Status          string     `gorm:"not null;size:20"`
	ErrorMessage    string     `gorm:"not null;default:''"`
	CreatedAt       time.Time  `gorm:"autoCreateTime"`
	ProcessedAt     *time.Time
}

func (NotificationOutboxModel) TableName() string { return "notification_outbox" }

func (m *NotificationOutboxModel) ToEntity() *entities.NotificationOutbox {
	return &entities.NotificationOutbox{
		ID: m.ID, TaskID: m.TaskID, RecipientUserID: m.RecipientUserID,
		Message: m.Message, Status: entities.OutboxStatus(m.Status),
		ErrorMessage: m.ErrorMessage, CreatedAt: m.CreatedAt, ProcessedAt: m.ProcessedAt,
	}
}

func NotificationOutboxModelFromEntity(e *entities.NotificationOutbox) *NotificationOutboxModel {
	return &NotificationOutboxModel{
		ID: e.ID, TaskID: e.TaskID, RecipientUserID: e.RecipientUserID,
		Message: e.Message, Status: string(e.Status),
		ErrorMessage: e.ErrorMessage, CreatedAt: e.CreatedAt, ProcessedAt: e.ProcessedAt,
	}
}
