package models

import (
	"github.com/gofrs/uuid"

	"gdcpay-todolist/internal/domains/entities"
)

type TeamModel struct {
	ID   uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Name string    `gorm:"not null;size:255"`
}

func (TeamModel) TableName() string { return "teams" }

func (m *TeamModel) ToEntity() *entities.Team {
	return &entities.Team{ID: m.ID, Name: m.Name}
}

func TeamModelFromEntity(e *entities.Team) *TeamModel {
	return &TeamModel{ID: e.ID, Name: e.Name}
}
