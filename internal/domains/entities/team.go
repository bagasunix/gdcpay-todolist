package entities

import "github.com/gofrs/uuid"

type Team struct {
	ID   uuid.UUID
	Name string
}
