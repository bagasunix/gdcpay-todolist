package postgresql

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gofrs/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"gdcpay-todolist/internal/domains/entities"
	"gdcpay-todolist/internal/domains/repositories"
	apperrors "gdcpay-todolist/shared/errors"
)

func setupUserRepo(t *testing.T) (repositories.UserRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: db}), &gorm.Config{})
	require.NoError(t, err)
	return NewUserRepository(gormDB), mock
}

func TestUserRepository_Create(t *testing.T) {
	repo, mock := setupUserRepo(t)

	userID := uuid.Must(uuid.NewV7())
	teamID := uuid.Must(uuid.NewV7())
	now := time.Now().Truncate(time.Second)

	mock.ExpectBegin()
	mock.ExpectQuery(`INSERT INTO "users"`).
		WithArgs(teamID, "Bagas", "bagas@test.com", "hash123", sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(userID.String()))
	mock.ExpectCommit()

	user := &entities.User{
		TeamID:       teamID,
		Name:         "Bagas",
		Email:        "bagas@test.com",
		PasswordHash: "hash123",
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	err := repo.Create(context.Background(), user)
	require.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepository_Create_UniqueViolation(t *testing.T) {
	repo, mock := setupUserRepo(t)

	teamID := uuid.Must(uuid.NewV7())
	now := time.Now().Truncate(time.Second)

	mock.ExpectBegin()
	mock.ExpectQuery(`INSERT INTO "users"`).
		WillReturnError(errors.New(`duplicate key value violates unique constraint "users_email_key"`))
	mock.ExpectRollback()

	user := &entities.User{
		TeamID:       teamID,
		Name:         "Bagas",
		Email:        "bagas@test.com",
		PasswordHash: "hash123",
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	err := repo.Create(context.Background(), user)
	require.Error(t, err)
	assert.True(t, apperrors.IsCode(err, "CONFLICT"))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepository_Create_DBError(t *testing.T) {
	repo, mock := setupUserRepo(t)

	teamID := uuid.Must(uuid.NewV7())
	now := time.Now().Truncate(time.Second)

	mock.ExpectBegin()
	mock.ExpectQuery(`INSERT INTO "users"`).
		WillReturnError(errors.New("connection refused"))
	mock.ExpectRollback()

	user := &entities.User{
		TeamID:       teamID,
		Name:         "Bagas",
		Email:        "bagas@test.com",
		PasswordHash: "hash123",
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	err := repo.Create(context.Background(), user)
	require.Error(t, err)
	assert.True(t, apperrors.IsCode(err, "DATABASE_ERROR"))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepository_FindByEmail_Found(t *testing.T) {
	repo, mock := setupUserRepo(t)

	userID := uuid.Must(uuid.NewV7())
	teamID := uuid.Must(uuid.NewV7())
	now := time.Now().Truncate(time.Second)

	rows := sqlmock.NewRows([]string{
		"id", "team_id", "name", "email", "password_hash", "created_at", "updated_at",
	}).AddRow(userID.String(), teamID.String(), "Bagas", "bagas@test.com", "hash", now, now)

	mock.ExpectQuery(`SELECT \* FROM "users" WHERE email = \$1 ORDER BY .+ LIMIT \$2`).
		WithArgs("bagas@test.com", 1).
		WillReturnRows(rows)

	result := repo.FindByEmail(context.Background(), "bagas@test.com")
	require.NoError(t, result.Error)
	assert.Equal(t, userID, result.Value.ID)
	assert.Equal(t, "bagas@test.com", result.Value.Email)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepository_FindByEmail_NotFound(t *testing.T) {
	repo, mock := setupUserRepo(t)

	mock.ExpectQuery(`SELECT \* FROM "users" WHERE email = \$1 ORDER BY .+ LIMIT \$2`).
		WithArgs("missing@test.com", 1).
		WillReturnError(gorm.ErrRecordNotFound)

	result := repo.FindByEmail(context.Background(), "missing@test.com")
	require.Error(t, result.Error)
	assert.True(t, apperrors.IsCode(result.Error, "NOT_FOUND"))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepository_FindByEmail_DBError(t *testing.T) {
	repo, mock := setupUserRepo(t)

	mock.ExpectQuery(`SELECT \* FROM "users" WHERE email = \$1 ORDER BY .+ LIMIT \$2`).
		WithArgs("test@test.com", 1).
		WillReturnError(errors.New("connection refused"))

	result := repo.FindByEmail(context.Background(), "test@test.com")
	require.Error(t, result.Error)
	assert.True(t, apperrors.IsCode(result.Error, "DATABASE_ERROR"))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepository_FindByID_Found(t *testing.T) {
	repo, mock := setupUserRepo(t)

	userID := uuid.Must(uuid.NewV7())
	teamID := uuid.Must(uuid.NewV7())
	now := time.Now().Truncate(time.Second)

	rows := sqlmock.NewRows([]string{
		"id", "team_id", "name", "email", "password_hash", "created_at", "updated_at",
	}).AddRow(userID.String(), teamID.String(), "Bagas", "bagas@test.com", "hash", now, now)

	mock.ExpectQuery(`SELECT \* FROM "users" WHERE id = \$1 ORDER BY .+ LIMIT \$2`).
		WithArgs(userID, 1).
		WillReturnRows(rows)

	result := repo.FindByID(context.Background(), userID)
	require.NoError(t, result.Error)
	assert.Equal(t, userID, result.Value.ID)
	assert.Equal(t, "Bagas", result.Value.Name)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepository_FindByID_NotFound(t *testing.T) {
	repo, mock := setupUserRepo(t)

	userID := uuid.Must(uuid.NewV7())

	mock.ExpectQuery(`SELECT \* FROM "users" WHERE id = \$1 ORDER BY .+ LIMIT \$2`).
		WithArgs(userID, 1).
		WillReturnError(gorm.ErrRecordNotFound)

	result := repo.FindByID(context.Background(), userID)
	require.Error(t, result.Error)
	assert.True(t, apperrors.IsCode(result.Error, "NOT_FOUND"))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepository_FindByID_DBError(t *testing.T) {
	repo, mock := setupUserRepo(t)

	userID := uuid.Must(uuid.NewV7())

	mock.ExpectQuery(`SELECT \* FROM "users" WHERE id = \$1 ORDER BY .+ LIMIT \$2`).
		WithArgs(userID, 1).
		WillReturnError(errors.New("timeout"))

	result := repo.FindByID(context.Background(), userID)
	require.Error(t, result.Error)
	assert.True(t, apperrors.IsCode(result.Error, "DATABASE_ERROR"))
	assert.NoError(t, mock.ExpectationsWereMet())
}
