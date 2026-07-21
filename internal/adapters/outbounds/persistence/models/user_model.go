package models

import (
	"time"

	"github.com/gofrs/uuid"

	"gdcpay-todolist/internal/domains/entities"
)

type UserModel struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TeamID       uuid.UUID `gorm:"type:uuid;not null"`
	Name         string    `gorm:"not null;size:255"`
	Email        string    `gorm:"uniqueIndex;not null;size:255"`
	PasswordHash string    `gorm:"not null"`
	CreatedAt    time.Time `gorm:"autoCreateTime"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime"`
}

func (UserModel) TableName() string { return "users" }

func (m *UserModel) ToEntity() *entities.User {
	return &entities.User{
		ID: m.ID, TeamID: m.TeamID, Name: m.Name, Email: m.Email,
		PasswordHash: m.PasswordHash, CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt,
	}
}

func UserModelFromEntity(e *entities.User) *UserModel {
	return &UserModel{
		ID: e.ID, TeamID: e.TeamID, Name: e.Name, Email: e.Email,
		PasswordHash: e.PasswordHash, CreatedAt: e.CreatedAt, UpdatedAt: e.UpdatedAt,
	}
}
