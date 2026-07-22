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

func setupTaskLogRepo(t *testing.T) (repositories.TaskLogRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: db}), &gorm.Config{})
	require.NoError(t, err)
	return NewTaskLogRepository(gormDB), mock
}

func TestTaskLogRepository_Create(t *testing.T) {
	repo, mock := setupTaskLogRepo(t)

	logID := uuid.Must(uuid.NewV7())
	taskID := uuid.Must(uuid.NewV7())
	actorID := uuid.Must(uuid.NewV7())
	now := time.Now().Truncate(time.Second)

	mock.ExpectBegin()
	mock.ExpectQuery(`INSERT INTO "task_logs"`).
		WithArgs(taskID, actorID, nil, nil, sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(logID.String()))
	mock.ExpectCommit()

	taskLog := &entities.TaskLog{
		TaskID:      taskID,
		ActorUserID: actorID,
		CreatedAt:   now,
	}

	err := repo.Create(context.Background(), taskLog)
	require.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestTaskLogRepository_Create_Error(t *testing.T) {
	repo, mock := setupTaskLogRepo(t)

	taskID := uuid.Must(uuid.NewV7())
	actorID := uuid.Must(uuid.NewV7())
	now := time.Now().Truncate(time.Second)

	mock.ExpectBegin()
	mock.ExpectQuery(`INSERT INTO "task_logs"`).
		WillReturnError(errors.New("db error"))
	mock.ExpectRollback()

	taskLog := &entities.TaskLog{
		TaskID:      taskID,
		ActorUserID: actorID,
		CreatedAt:   now,
	}

	err := repo.Create(context.Background(), taskLog)
	require.Error(t, err)
	assert.True(t, apperrors.IsCode(err, "DATABASE_ERROR"))
	assert.NoError(t, mock.ExpectationsWereMet())
}
