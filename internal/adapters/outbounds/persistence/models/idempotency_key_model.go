package models

import (
	"time"

	"github.com/gofrs/uuid"

	"gdcpay-todolist/internal/domains/entities"
)

type IdempotencyKeyModel struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	IdempotencyKey uuid.UUID `gorm:"column:idempotency_key;type:uuid;not null"`
	UserID         uuid.UUID `gorm:"type:uuid;not null"`
	ResponseStatus int       `gorm:"not null"`
	ResponseBody   []byte    `gorm:"type:jsonb;not null"`
	CreatedAt      time.Time `gorm:"autoCreateTime"`
	ExpiresAt      time.Time `gorm:"not null"`
}

func (IdempotencyKeyModel) TableName() string { return "idempotency_keys" }

func (m *IdempotencyKeyModel) ToEntity() *entities.IdempotencyKey {
	return &entities.IdempotencyKey{
		ID: m.ID, IdempotencyKey: m.IdempotencyKey.String(), UserID: m.UserID,
		ResponseStatus: m.ResponseStatus, ResponseBody: m.ResponseBody,
		CreatedAt: m.CreatedAt, ExpiresAt: m.ExpiresAt,
	}
}

func IdempotencyKeyModelFromEntity(e *entities.IdempotencyKey) *IdempotencyKeyModel {
	key, _ := uuid.FromString(e.IdempotencyKey)
	return &IdempotencyKeyModel{
		ID: e.ID, IdempotencyKey: key, UserID: e.UserID,
		ResponseStatus: e.ResponseStatus, ResponseBody: e.ResponseBody,
		CreatedAt: e.CreatedAt, ExpiresAt: e.ExpiresAt,
	}
}
