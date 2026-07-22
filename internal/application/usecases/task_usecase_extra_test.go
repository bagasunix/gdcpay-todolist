package usecases

import (
	"context"
	"errors"
	"testing"

	"github.com/gofrs/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	appdtos "gdcpay-todolist/internal/application/dtos"
	"gdcpay-todolist/internal/domains/entities"
	"gdcpay-todolist/internal/domains/repositories"
	"gdcpay-todolist/shared/constants"
	apperrors "gdcpay-todolist/shared/errors"
)


func TestCreateTask_TryLockError(t *testing.T) {
	taskRepo := newMockTaskRepo()
	idemRepo := newMockIdemRepo()
	idemRepo.lockErr = errors.New("redis down")

	repos := &mockRepos{
		task: taskRepo, user: newMockUserRepo(), taskLog: &mockTaskLogRepo{}, tx: &mockTxManager{},
	}
	uc := &taskUsecaseImpl{repos: repos, idemRepo: idemRepo, logger: newLogger()}

	_, err := uc.CreateTask(context.Background(), appdtos.CreateTaskInput{
		IdempotencyKey: "k", UserID: uuid.Must(uuid.NewV7()), Title: "T",
	})
	require.Error(t, err)
	appErr := apperrors.AsAppError(err)
	require.NotNil(t, appErr)
	assert.Equal(t, constants.ErrCodeCache, appErr.Code)
}


func TestListTasks_RepoError(t *testing.T) {
	taskRepo := &errorTaskRepo{
		mockTaskRepo: newMockTaskRepo(),
		findAllFn: func(_ context.Context, _ repositories.TaskFilter) repositories.SliceResult[*entities.Task] {
			return repositories.SliceResult[*entities.Task]{Error: errors.New("db timeout")}
		},
	}

	repos := &mockRepos{
		task: taskRepo, user: newMockUserRepo(), taskLog: &mockTaskLogRepo{}, tx: &mockTxManager{},
	}
	uc := &taskUsecaseImpl{repos: repos, idemRepo: newMockIdemRepo(), logger: newLogger()}

	_, err := uc.ListTasks(context.Background(), appdtos.ListTasksInput{
		UserID: uuid.Must(uuid.NewV7()), Page: 1, Limit: 10,
	})
	assert.Error(t, err)
}


func TestUpdateTask_Forbidden_AssigneeAllowed(t *testing.T) {
	uc, taskRepo, _, _ := setupTaskUsecase()
	ctx := context.Background()

	owner := uuid.Must(uuid.NewV7())
	assignee := uuid.Must(uuid.NewV7())
	taskID := uuid.Must(uuid.NewV7())

	taskRepo.tasks[taskID] = &entities.Task{
		ID: taskID, OwnerID: owner, AssigneeID: &assignee,
		Title: "T", Description: "D", Status: entities.TaskStatusPending,
	}

	out, err := uc.UpdateTask(ctx, appdtos.UpdateTaskInput{
		UserID: assignee, TaskID: taskID, Title: "New", Status: "done",
	})
	require.NoError(t, err)
	assert.Equal(t, "New", out.Title)
}


func TestDeleteTask_Forbidden_AssigneeCannotDelete(t *testing.T) {
	uc, taskRepo, _, _ := setupTaskUsecase()
	ctx := context.Background()

	owner := uuid.Must(uuid.NewV7())
	assignee := uuid.Must(uuid.NewV7())
	taskID := uuid.Must(uuid.NewV7())

	taskRepo.tasks[taskID] = &entities.Task{
		ID: taskID, OwnerID: owner, AssigneeID: &assignee, Title: "T",
	}

	err := uc.DeleteTask(ctx, appdtos.DeleteTaskInput{UserID: assignee, TaskID: taskID})
	assert.Error(t, err)
}


func TestAssignTask_TaskNotFound(t *testing.T) {
	taskRepo := newMockTaskRepo()
	userRepo := newMockUserRepo()

	repos := &mockRepos{
		task: taskRepo, user: userRepo, taskLog: &mockTaskLogRepo{}, tx: &mockTxManager{},
	}
	uc := &taskUsecaseImpl{repos: repos, idemRepo: newMockIdemRepo(), logger: newLogger()}

	_, err := uc.AssignTask(context.Background(), appdtos.AssignTaskInput{
		ActorUserID: uuid.Must(uuid.NewV7()), TaskID: uuid.Must(uuid.NewV7()), NewAssigneeID: uuid.Must(uuid.NewV7()),
	})
	assert.Error(t, err)
}

func TestAssignTask_AssigneeNotFound(t *testing.T) {
	taskRepo := newMockTaskRepo()
	userRepo := newMockUserRepo()

	owner := &entities.User{ID: uuid.Must(uuid.NewV7()), TeamID: uuid.Must(uuid.NewV7()), Name: "O", Email: "o@t.com"}
	userRepo.users[owner.ID] = owner

	taskID := uuid.Must(uuid.NewV7())
	taskRepo.tasks[taskID] = &entities.Task{
		ID: taskID, OwnerID: owner.ID, AssigneeID: &owner.ID,
		Status: entities.TaskStatusPending,
	}

	repos := &mockRepos{
		task: taskRepo, user: userRepo, taskLog: &mockTaskLogRepo{}, tx: &mockTxManager{},
	}
	uc := &taskUsecaseImpl{repos: repos, idemRepo: newMockIdemRepo(), logger: newLogger()}

	_, err := uc.AssignTask(context.Background(), appdtos.AssignTaskInput{
		ActorUserID: owner.ID, TaskID: taskID, NewAssigneeID: uuid.Must(uuid.NewV7()),
	})
	require.Error(t, err)
	appErr := apperrors.AsAppError(err)
	require.NotNil(t, appErr)
	assert.Equal(t, constants.ErrCodeNotFound, appErr.Code)
}
