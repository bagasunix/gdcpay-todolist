package postgresql

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gofrs/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"gdcpay-todolist/internal/domains/repositories"
	apperrors "gdcpay-todolist/shared/errors"
)

func setupTeamRepo(t *testing.T) (repositories.TeamRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: db}), &gorm.Config{})
	require.NoError(t, err)
	return NewTeamRepository(gormDB), mock
}

func TestTeamRepository_FindByID_Found(t *testing.T) {
	repo, mock := setupTeamRepo(t)

	teamID := uuid.Must(uuid.NewV7())

	rows := sqlmock.NewRows([]string{
		"id", "name",
	}).AddRow(teamID.String(), "Engineering")

	mock.ExpectQuery(`SELECT \* FROM "teams" WHERE id = \$1 ORDER BY .+ LIMIT \$2`).
		WithArgs(teamID, 1).
		WillReturnRows(rows)

	result := repo.FindByID(context.Background(), teamID)
	require.NoError(t, result.Error)
	assert.Equal(t, teamID, result.Value.ID)
	assert.Equal(t, "Engineering", result.Value.Name)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestTeamRepository_FindByID_NotFound(t *testing.T) {
	repo, mock := setupTeamRepo(t)

	teamID := uuid.Must(uuid.NewV7())

	mock.ExpectQuery(`SELECT \* FROM "teams" WHERE id = \$1 ORDER BY .+ LIMIT \$2`).
		WithArgs(teamID, 1).
		WillReturnError(gorm.ErrRecordNotFound)

	result := repo.FindByID(context.Background(), teamID)
	require.Error(t, result.Error)
	assert.True(t, apperrors.IsCode(result.Error, "NOT_FOUND"))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestTeamRepository_FindByID_DBError(t *testing.T) {
	repo, mock := setupTeamRepo(t)

	teamID := uuid.Must(uuid.NewV7())

	mock.ExpectQuery(`SELECT \* FROM "teams" WHERE id = \$1 ORDER BY .+ LIMIT \$2`).
		WithArgs(teamID, 1).
		WillReturnError(errors.New("connection refused"))

	result := repo.FindByID(context.Background(), teamID)
	require.Error(t, result.Error)
	assert.True(t, apperrors.IsCode(result.Error, "DATABASE_ERROR"))
	assert.NoError(t, mock.ExpectationsWereMet())
}
