package postgresql

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestNewRepositoriesPostgres(t *testing.T) {
	db, _, err := sqlmock.New()
	require.NoError(t, err)

	gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: db}), &gorm.Config{})
	require.NoError(t, err)

	repos := NewRepositoriesPostgres(gormDB)

	assert.NotNil(t, repos)
	assert.NotNil(t, repos.GetUser())
	assert.NotNil(t, repos.GetTeam())
	assert.NotNil(t, repos.GetTask())
	assert.NotNil(t, repos.GetTaskLog())
	assert.NotNil(t, repos.GetTxManager())
}
