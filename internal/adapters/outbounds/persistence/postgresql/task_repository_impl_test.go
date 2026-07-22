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

func setupTaskRepo(t *testing.T) (repositories.TaskRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: db}), &gorm.Config{})
	require.NoError(t, err)
	return NewTaskRepository(gormDB), mock
}

func TestTaskRepository_Create(t *testing.T) {
	repo, mock := setupTaskRepo(t)

	ownerID := uuid.Must(uuid.NewV7())
	taskID := uuid.Must(uuid.NewV7())
	now := time.Now().Truncate(time.Second)

	mock.ExpectBegin()
	mock.ExpectQuery(`INSERT INTO "tasks"`).
		WithArgs(ownerID, nil, "Test Task", "Description", "pending", sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(taskID.String()))
	mock.ExpectCommit()

	task := &entities.Task{
		OwnerID:     ownerID,
		Title:       "Test Task",
		Description: "Description",
		Status:      entities.TaskStatusPending,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	err := repo.Create(context.Background(), task)
	require.NoError(t, err)
	assert.Equal(t, taskID, task.ID)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestTaskRepository_Create_Error(t *testing.T) {
	repo, mock := setupTaskRepo(t)

	ownerID := uuid.Must(uuid.NewV7())
	now := time.Now().Truncate(time.Second)

	mock.ExpectBegin()
	mock.ExpectQuery(`INSERT INTO "tasks"`).
		WillReturnError(errors.New("db error"))
	mock.ExpectRollback()

	task := &entities.Task{
		OwnerID:     ownerID,
		Title:       "Test Task",
		Description: "Description",
		Status:      entities.TaskStatusPending,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	err := repo.Create(context.Background(), task)
	require.Error(t, err)
	assert.True(t, apperrors.IsCode(err, "DATABASE_ERROR"))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestTaskRepository_FindByID_Found(t *testing.T) {
	repo, mock := setupTaskRepo(t)

	taskID := uuid.Must(uuid.NewV7())
	ownerID := uuid.Must(uuid.NewV7())
	now := time.Now().Truncate(time.Second)

	rows := sqlmock.NewRows([]string{
		"id", "owner_id", "assignee_id", "title", "description", "status", "created_at", "updated_at",
	}).AddRow(taskID.String(), ownerID.String(), nil, "Title", "Desc", "pending", now, now)

	mock.ExpectQuery(`SELECT \* FROM "tasks" WHERE id = \$1 ORDER BY .+ LIMIT \$2`).
		WithArgs(taskID, 1).
		WillReturnRows(rows)

	result := repo.FindByID(context.Background(), taskID)
	require.NoError(t, result.Error)
	assert.Equal(t, taskID, result.Value.ID)
	assert.Equal(t, "Title", result.Value.Title)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestTaskRepository_FindByID_NotFound(t *testing.T) {
	repo, mock := setupTaskRepo(t)

	taskID := uuid.Must(uuid.NewV7())

	mock.ExpectQuery(`SELECT \* FROM "tasks" WHERE id = \$1 ORDER BY .+ LIMIT \$2`).
		WithArgs(taskID, 1).
		WillReturnError(gorm.ErrRecordNotFound)

	result := repo.FindByID(context.Background(), taskID)
	require.Error(t, result.Error)
	assert.True(t, apperrors.IsCode(result.Error, "NOT_FOUND"))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestTaskRepository_FindByID_DBError(t *testing.T) {
	repo, mock := setupTaskRepo(t)

	taskID := uuid.Must(uuid.NewV7())

	mock.ExpectQuery(`SELECT \* FROM "tasks" WHERE id = \$1 ORDER BY .+ LIMIT \$2`).
		WithArgs(taskID, 1).
		WillReturnError(errors.New("connection refused"))

	result := repo.FindByID(context.Background(), taskID)
	require.Error(t, result.Error)
	assert.True(t, apperrors.IsCode(result.Error, "DATABASE_ERROR"))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestTaskRepository_FindByIDForUpdate_Found(t *testing.T) {
	repo, mock := setupTaskRepo(t)

	taskID := uuid.Must(uuid.NewV7())
	ownerID := uuid.Must(uuid.NewV7())
	now := time.Now().Truncate(time.Second)

	rows := sqlmock.NewRows([]string{
		"id", "owner_id", "assignee_id", "title", "description", "status", "created_at", "updated_at",
	}).AddRow(taskID.String(), ownerID.String(), nil, "Title", "Desc", "pending", now, now)

	mock.ExpectQuery(`SELECT \* FROM "tasks" WHERE id = \$1 ORDER BY .+ LIMIT \$2 FOR UPDATE`).
		WithArgs(taskID, 1).
		WillReturnRows(rows)

	result := repo.FindByIDForUpdate(context.Background(), taskID)
	require.NoError(t, result.Error)
	assert.Equal(t, taskID, result.Value.ID)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestTaskRepository_FindByIDForUpdate_NotFound(t *testing.T) {
	repo, mock := setupTaskRepo(t)

	taskID := uuid.Must(uuid.NewV7())

	mock.ExpectQuery(`SELECT \* FROM "tasks" WHERE id = \$1 ORDER BY .+ LIMIT \$2 FOR UPDATE`).
		WithArgs(taskID, 1).
		WillReturnError(gorm.ErrRecordNotFound)

	result := repo.FindByIDForUpdate(context.Background(), taskID)
	require.Error(t, result.Error)
	assert.True(t, apperrors.IsCode(result.Error, "NOT_FOUND"))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestTaskRepository_FindByIDForUpdate_DBError(t *testing.T) {
	repo, mock := setupTaskRepo(t)

	taskID := uuid.Must(uuid.NewV7())

	mock.ExpectQuery(`SELECT \* FROM "tasks" WHERE id = \$1 ORDER BY .+ LIMIT \$2 FOR UPDATE`).
		WithArgs(taskID, 1).
		WillReturnError(errors.New("timeout"))

	result := repo.FindByIDForUpdate(context.Background(), taskID)
	require.Error(t, result.Error)
	assert.True(t, apperrors.IsCode(result.Error, "DATABASE_ERROR"))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestTaskRepository_FindAll(t *testing.T) {
	repo, mock := setupTaskRepo(t)

	userID := uuid.Must(uuid.NewV7())
	taskID := uuid.Must(uuid.NewV7())
	ownerID := uuid.Must(uuid.NewV7())
	now := time.Now().Truncate(time.Second)

	countRows := sqlmock.NewRows([]string{"count"}).AddRow(1)
	mock.ExpectQuery(`SELECT count\(\*\) FROM "tasks" WHERE owner_id = \$1 OR assignee_id = \$2`).
		WithArgs(userID, userID).
		WillReturnRows(countRows)

	findRows := sqlmock.NewRows([]string{
		"id", "owner_id", "assignee_id", "title", "description", "status", "created_at", "updated_at",
	}).AddRow(taskID.String(), ownerID.String(), nil, "Title", "Desc", "pending", now, now)
	mock.ExpectQuery(`SELECT \* FROM "tasks" WHERE owner_id = \$1 OR assignee_id = \$2 ORDER BY created_at DESC LIMIT \$3`).
		WithArgs(userID, userID, 10).
		WillReturnRows(findRows)

	filter := repositories.TaskFilter{
		UserID: userID,
		Status: "",
		Search: "",
		Page:   1,
		Limit:  10,
	}

	result := repo.FindAll(context.Background(), filter)
	require.NoError(t, result.Error)
	assert.Len(t, result.Value, 1)
	assert.Equal(t, int64(1), result.Total)
	assert.Equal(t, 1, result.Page)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestTaskRepository_FindAll_WithFilters(t *testing.T) {
	repo, mock := setupTaskRepo(t)

	userID := uuid.Must(uuid.NewV7())

	countRows := sqlmock.NewRows([]string{"count"}).AddRow(0)
	mock.ExpectQuery(`SELECT count\(\*\) FROM "tasks" WHERE \(owner_id = \$1 OR assignee_id = \$2\) AND status = \$3 AND title ILIKE \$4`).
		WithArgs(userID, userID, "done", "%test%").
		WillReturnRows(countRows)

	findRows := sqlmock.NewRows([]string{
		"id", "owner_id", "assignee_id", "title", "description", "status", "created_at", "updated_at",
	})
	mock.ExpectQuery(`SELECT \* FROM "tasks" WHERE \(owner_id = \$1 OR assignee_id = \$2\) AND status = \$3 AND title ILIKE \$4 ORDER BY created_at DESC LIMIT \$5`).
		WithArgs(userID, userID, "done", "%test%", 10).
		WillReturnRows(findRows)

	filter := repositories.TaskFilter{
		UserID: userID,
		Status: "done",
		Search: "test",
		Page:   1,
		Limit:  10,
	}

	result := repo.FindAll(context.Background(), filter)
	require.NoError(t, result.Error)
	assert.Len(t, result.Value, 0)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestTaskRepository_FindAll_CountError(t *testing.T) {
	repo, mock := setupTaskRepo(t)

	userID := uuid.Must(uuid.NewV7())

	mock.ExpectQuery(`SELECT count\(\*\) FROM "tasks" WHERE owner_id = \$1 OR assignee_id = \$2`).
		WithArgs(userID, userID).
		WillReturnError(errors.New("count error"))

	filter := repositories.TaskFilter{UserID: userID, Page: 1, Limit: 10}
	result := repo.FindAll(context.Background(), filter)
	require.Error(t, result.Error)
	assert.True(t, apperrors.IsCode(result.Error, "DATABASE_ERROR"))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestTaskRepository_FindAll_FindError(t *testing.T) {
	repo, mock := setupTaskRepo(t)

	userID := uuid.Must(uuid.NewV7())

	countRows := sqlmock.NewRows([]string{"count"}).AddRow(1)
	mock.ExpectQuery(`SELECT count\(\*\) FROM "tasks" WHERE owner_id = \$1 OR assignee_id = \$2`).
		WithArgs(userID, userID).
		WillReturnRows(countRows)

	mock.ExpectQuery(`SELECT \* FROM "tasks" WHERE owner_id = \$1 OR assignee_id = \$2 ORDER BY created_at DESC LIMIT \$3`).
		WithArgs(userID, userID, 10).
		WillReturnError(errors.New("find error"))

	filter := repositories.TaskFilter{UserID: userID, Page: 1, Limit: 10}
	result := repo.FindAll(context.Background(), filter)
	require.Error(t, result.Error)
	assert.True(t, apperrors.IsCode(result.Error, "DATABASE_ERROR"))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestTaskRepository_FindAll_DefaultPagination(t *testing.T) {
	repo, mock := setupTaskRepo(t)

	userID := uuid.Must(uuid.NewV7())

	countRows := sqlmock.NewRows([]string{"count"}).AddRow(0)
	mock.ExpectQuery(`SELECT count\(\*\) FROM "tasks" WHERE owner_id = \$1 OR assignee_id = \$2`).
		WithArgs(userID, userID).
		WillReturnRows(countRows)

	findRows := sqlmock.NewRows([]string{
		"id", "owner_id", "assignee_id", "title", "description", "status", "created_at", "updated_at",
	})
	mock.ExpectQuery(`SELECT \* FROM "tasks" WHERE owner_id = \$1 OR assignee_id = \$2 ORDER BY created_at DESC LIMIT \$3`).
		WithArgs(userID, userID, 10).
		WillReturnRows(findRows)

	filter := repositories.TaskFilter{UserID: userID, Page: 0, Limit: 0}
	result := repo.FindAll(context.Background(), filter)
	require.NoError(t, result.Error)
	assert.Equal(t, 1, result.Page)
	assert.Equal(t, 10, result.PageSize)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestTaskRepository_Update(t *testing.T) {
	repo, mock := setupTaskRepo(t)

	taskID := uuid.Must(uuid.NewV7())
	ownerID := uuid.Must(uuid.NewV7())
	now := time.Now().Truncate(time.Second)

	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE "tasks" SET`).
		WithArgs(ownerID, nil, "Updated", "Desc", "done", sqlmock.AnyArg(), sqlmock.AnyArg(), taskID).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	task := &entities.Task{
		ID:          taskID,
		OwnerID:     ownerID,
		Title:       "Updated",
		Description: "Desc",
		Status:      entities.TaskStatusDone,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	err := repo.Update(context.Background(), task)
	require.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestTaskRepository_Update_Error(t *testing.T) {
	repo, mock := setupTaskRepo(t)

	taskID := uuid.Must(uuid.NewV7())
	ownerID := uuid.Must(uuid.NewV7())
	now := time.Now().Truncate(time.Second)

	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE "tasks" SET`).
		WillReturnError(errors.New("update error"))
	mock.ExpectRollback()

	task := &entities.Task{
		ID:          taskID,
		OwnerID:     ownerID,
		Title:       "Updated",
		Description: "Desc",
		Status:      entities.TaskStatusDone,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	err := repo.Update(context.Background(), task)
	require.Error(t, err)
	assert.True(t, apperrors.IsCode(err, "DATABASE_ERROR"))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestTaskRepository_Delete(t *testing.T) {
	repo, mock := setupTaskRepo(t)

	taskID := uuid.Must(uuid.NewV7())

	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM "tasks" WHERE id = \$1`).
		WithArgs(taskID).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	err := repo.Delete(context.Background(), taskID)
	require.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestTaskRepository_Delete_Error(t *testing.T) {
	repo, mock := setupTaskRepo(t)

	taskID := uuid.Must(uuid.NewV7())

	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM "tasks" WHERE id = \$1`).
		WithArgs(taskID).
		WillReturnError(errors.New("delete error"))
	mock.ExpectRollback()

	err := repo.Delete(context.Background(), taskID)
	require.Error(t, err)
	assert.True(t, apperrors.IsCode(err, "DATABASE_ERROR"))
	assert.NoError(t, mock.ExpectationsWereMet())
}
