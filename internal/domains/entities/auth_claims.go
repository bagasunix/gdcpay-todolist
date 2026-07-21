package entities

import (
	"github.com/gofrs/uuid"
	"github.com/golang-jwt/jwt/v5"
)

type AuthClaims struct {
	UserID uuid.UUID `json:"user_id"`
	TeamID uuid.UUID `json:"team_id"`
	jwt.RegisteredClaims
}
