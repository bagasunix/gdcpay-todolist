package helpers

import (
	"github.com/gofrs/uuid"
	"github.com/phuslu/log"
)

func GenerateUUIDV7(logger *log.Logger) (uuid.UUID, error) {
	id, err := uuid.NewV7()
	if err != nil && logger != nil {
		logger.Error().Err(err).Str("type", "uuid").Str("version", "v7").Msg("failed to generate UUID v7")
	}
	return id, err
}

func MustGenerateUUIDV4() uuid.UUID {
	id, err := uuid.NewV4()
	if err != nil {
		log.Error().Err(err).Msg("failed to generate UUID v4; returning uuid.Nil")
		return uuid.Nil
	}
	return id
}

func MustGenerateUUIDV7() uuid.UUID {
	id, err := uuid.NewV7()
	if err != nil {
		log.Error().Err(err).Msg("failed to generate UUID v7; returning uuid.Nil")
		return uuid.Nil
	}
	return id
}
