package dtos

import "github.com/gofrs/uuid"

type RegisterInput struct {
	TeamID   uuid.UUID
	Name     string
	Email    string
	Password string
}

type RegisterOutput struct {
	ID     uuid.UUID
	TeamID uuid.UUID
	Name   string
	Email  string
}

type LoginInput struct {
	Email    string
	Password string
}

type LoginOutput struct {
	AccessToken string
	TokenType   string
	ExpiresIn   int64
	UserID      uuid.UUID
	TeamID      uuid.UUID
}
