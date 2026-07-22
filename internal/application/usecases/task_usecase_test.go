package usecases

import (
	"context"
	"testing"

	"github.com/gofrs/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	appdtos "gdcpay-todolist/internal/application/dtos"
	"gdcpay-todolist/internal/domains/entities"
	"gdcpay-todolist/shared/constants"
	apperrors "gdcpay-todolist/shared/errors"
)


func TestCreateTask_Success(t *testing.T) {
	uc, taskRepo, _, _ := setupTaskUsecase()
	userID := uuid.Must(uuid.NewV7())
	ctx := context.Background()

	input := appdtos.CreateTaskInput{
		IdempotencyKey: "key-1",
		UserID:         userID,
		Title:          "New Task",
		Description:    "Desc",
	}

	out, err := uc.CreateTask(ctx, input)
	require.NoError(t, err)
	assert.Equal(t, "New Task", out.Title)
	assert.Equal(t, userID, out.OwnerID)
	assert.Equal(t, string(entities.TaskStatusPending), out.Status)
	assert.Len(t, taskRepo.tasks, 1)
}

func TestCreateTask_Idempotent_CacheHit(t *testing.T) {
	uc, taskRepo, _, _ := setupTaskUsecase()
	ctx := context.Background()

	input := appdtos.CreateTaskInput{
		IdempotencyKey: "key-dup",
		UserID:         uuid.Must(uuid.NewV7()),
		Title:          "First",
	}

	_, err := uc.CreateTask(ctx, input)
	require.NoError(t, err)

	count := len(taskRepo.tasks)
	input.Title = "Second"
	out, err := uc.CreateTask(ctx, input)
	require.NoError(t, err)

	assert.Equal(t, count, len(taskRepo.tasks))
	assert.Equal(t, "First", out.Title)
}


func TestListTasks_FiltersByUser(t *testing.T) {
	uc, taskRepo, _, _ := setupTaskUsecase()
	ctx := context.Background()

	user1 := uuid.Must(uuid.NewV7())
	user2 := uuid.Must(uuid.NewV7())

	taskRepo.tasks[uuid.Must(uuid.NewV7())] = &entities.Task{
		ID: uuid.Must(uuid.NewV7()), OwnerID: user1, Title: "User1 Task",
		Status: entities.TaskStatusPending,
	}
	taskRepo.tasks[uuid.Must(uuid.NewV7())] = &entities.Task{
		ID: uuid.Must(uuid.NewV7()), OwnerID: user2, Title: "User2 Task",
		Status: entities.TaskStatusPending,
	}

	out, err := uc.ListTasks(ctx, appdtos.ListTasksInput{
		UserID: user1, Page: 1, Limit: 10,
	})
	require.NoError(t, err)
	assert.Len(t, out.Tasks, 1)
	if len(out.Tasks) > 0 {
		assert.Equal(t, "User1 Task", out.Tasks[0].Title)
	}
}


func TestGetTask_Authorized(t *testing.T) {
	uc, taskRepo, _, _ := setupTaskUsecase()
	ctx := context.Background()

	userID := uuid.Must(uuid.NewV7())
	taskID := uuid.Must(uuid.NewV7())

	taskRepo.tasks[taskID] = &entities.Task{
		ID: taskID, OwnerID: userID, Title: "My Task",
		Status: entities.TaskStatusPending,
	}

	out, err := uc.GetTask(ctx, appdtos.GetTaskInput{UserID: userID, TaskID: taskID})
	require.NoError(t, err)
	assert.Equal(t, "My Task", out.Title)
}

func TestGetTask_Forbidden(t *testing.T) {
	uc, taskRepo, _, _ := setupTaskUsecase()
	ctx := context.Background()

	owner := uuid.Must(uuid.NewV7())
	stranger := uuid.Must(uuid.NewV7())
	taskID := uuid.Must(uuid.NewV7())

	taskRepo.tasks[taskID] = &entities.Task{
		ID: taskID, OwnerID: owner, AssigneeID: nil,
		Title: "Not Yours", Status: entities.TaskStatusPending,
	}

	_, err := uc.GetTask(ctx, appdtos.GetTaskInput{UserID: stranger, TaskID: taskID})
	require.Error(t, err)
	appErr := apperrors.AsAppError(err)
	require.NotNil(t, appErr)
	assert.Equal(t, constants.ErrCodeForbidden, appErr.Code)
}

func TestGetTask_AssigneeCanAccess(t *testing.T) {
	uc, taskRepo, _, _ := setupTaskUsecase()
	ctx := context.Background()

	owner := uuid.Must(uuid.NewV7())
	assignee := uuid.Must(uuid.NewV7())
	taskID := uuid.Must(uuid.NewV7())

	taskRepo.tasks[taskID] = &entities.Task{
		ID: taskID, OwnerID: owner, AssigneeID: &assignee,
		Title: "Shared", Status: entities.TaskStatusPending,
	}

	out, err := uc.GetTask(ctx, appdtos.GetTaskInput{UserID: assignee, TaskID: taskID})
	require.NoError(t, err)
	assert.Equal(t, "Shared", out.Title)
}

func TestGetTask_NotFound(t *testing.T) {
	uc, _, _, _ := setupTaskUsecase()
	ctx := context.Background()

	_, err := uc.GetTask(ctx, appdtos.GetTaskInput{
		UserID: uuid.Must(uuid.NewV7()), TaskID: uuid.Must(uuid.NewV7()),
	})
	assert.Error(t, err)
}


func TestUpdateTask_Success(t *testing.T) {
	uc, taskRepo, _, _ := setupTaskUsecase()
	ctx := context.Background()

	userID := uuid.Must(uuid.NewV7())
	taskID := uuid.Must(uuid.NewV7())

	taskRepo.tasks[taskID] = &entities.Task{
		ID: taskID, OwnerID: userID, Title: "Old", Description: "Old Desc",
		Status: entities.TaskStatusPending,
	}

	out, err := uc.UpdateTask(ctx, appdtos.UpdateTaskInput{
		UserID: userID, TaskID: taskID,
		Title: "New", Description: "New Desc", Status: "done",
	})
	require.NoError(t, err)
	assert.Equal(t, "New", out.Title)
	assert.Equal(t, "New Desc", out.Description)
	assert.Equal(t, "done", out.Status)
}

func TestUpdateTask_InvalidStatus(t *testing.T) {
	uc, taskRepo, _, _ := setupTaskUsecase()
	ctx := context.Background()

	userID := uuid.Must(uuid.NewV7())
	taskID := uuid.Must(uuid.NewV7())

	taskRepo.tasks[taskID] = &entities.Task{
		ID: taskID, OwnerID: userID, Status: entities.TaskStatusPending,
	}

	_, err := uc.UpdateTask(ctx, appdtos.UpdateTaskInput{
		UserID: userID, TaskID: taskID, Status: "invalid",
	})
	require.Error(t, err)
	appErr := apperrors.AsAppError(err)
	require.NotNil(t, appErr)
	assert.Equal(t, constants.ErrCodeValidation, appErr.Code)
}

func TestUpdateTask_Forbidden(t *testing.T) {
	uc, taskRepo, _, _ := setupTaskUsecase()
	ctx := context.Background()

	owner := uuid.Must(uuid.NewV7())
	stranger := uuid.Must(uuid.NewV7())
	taskID := uuid.Must(uuid.NewV7())

	taskRepo.tasks[taskID] = &entities.Task{
		ID: taskID, OwnerID: owner, Status: entities.TaskStatusPending,
	}

	_, err := uc.UpdateTask(ctx, appdtos.UpdateTaskInput{
		UserID: stranger, TaskID: taskID, Status: "done",
	})
	assert.Error(t, err)
}


func TestDeleteTask_Success(t *testing.T) {
	uc, taskRepo, _, _ := setupTaskUsecase()
	ctx := context.Background()

	owner := uuid.Must(uuid.NewV7())
	taskID := uuid.Must(uuid.NewV7())

	taskRepo.tasks[taskID] = &entities.Task{
		ID: taskID, OwnerID: owner, Title: "Delete Me",
	}

	err := uc.DeleteTask(ctx, appdtos.DeleteTaskInput{UserID: owner, TaskID: taskID})
	require.NoError(t, err)
	_, exists := taskRepo.tasks[taskID]
	assert.False(t, exists)
}

func TestDeleteTask_Forbidden(t *testing.T) {
	uc, taskRepo, _, _ := setupTaskUsecase()
	ctx := context.Background()

	owner := uuid.Must(uuid.NewV7())
	stranger := uuid.Must(uuid.NewV7())
	taskID := uuid.Must(uuid.NewV7())

	taskRepo.tasks[taskID] = &entities.Task{
		ID: taskID, OwnerID: owner, Title: "Protected",
	}

	err := uc.DeleteTask(ctx, appdtos.DeleteTaskInput{UserID: stranger, TaskID: taskID})
	assert.Error(t, err)
}

func TestDeleteTask_NotFound(t *testing.T) {
	uc, _, _, _ := setupTaskUsecase()
	ctx := context.Background()

	err := uc.DeleteTask(ctx, appdtos.DeleteTaskInput{
		UserID: uuid.Must(uuid.NewV7()), TaskID: uuid.Must(uuid.NewV7()),
	})
	assert.Error(t, err)
}


func TestAssignTask_SameTeam(t *testing.T) {
	taskRepo := newMockTaskRepo()
	userRepo := newMockUserRepo()
	taskLogRepo := &mockTaskLogRepo{}
	idemRepo := newMockIdemRepo()

	repos := &mockRepos{
		task: taskRepo, user: userRepo, taskLog: taskLogRepo, tx: &mockTxManager{},
	}
	uc := &taskUsecaseImpl{repos: repos, idemRepo: idemRepo, logger: newLogger()}

	ctx := context.Background()
	teamID := uuid.Must(uuid.NewV7())
	owner := &entities.User{ID: uuid.Must(uuid.NewV7()), TeamID: teamID, Name: "Owner", Email: "o@t.com"}
	assignee := &entities.User{ID: uuid.Must(uuid.NewV7()), TeamID: teamID, Name: "Assignee", Email: "a@t.com"}
	userRepo.users[owner.ID] = owner
	userRepo.users[assignee.ID] = assignee

	taskID := uuid.Must(uuid.NewV7())
	taskRepo.tasks[taskID] = &entities.Task{
		ID: taskID, OwnerID: owner.ID, AssigneeID: &owner.ID,
		Title: "Reassign", Status: entities.TaskStatusPending,
	}

	out, err := uc.AssignTask(ctx, appdtos.AssignTaskInput{
		ActorUserID: owner.ID, TaskID: taskID, NewAssigneeID: assignee.ID,
	})
	require.NoError(t, err)
	require.NotNil(t, out.AssigneeID)
	assert.Equal(t, assignee.ID, *out.AssigneeID)
	assert.Len(t, taskLogRepo.logs, 1)
}

func TestAssignTask_DifferentTeam(t *testing.T) {
	taskRepo := newMockTaskRepo()
	userRepo := newMockUserRepo()
	taskLogRepo := &mockTaskLogRepo{}
	idemRepo := newMockIdemRepo()

	repos := &mockRepos{
		task: taskRepo, user: userRepo, taskLog: taskLogRepo, tx: &mockTxManager{},
	}
	uc := &taskUsecaseImpl{repos: repos, idemRepo: idemRepo, logger: newLogger()}

	ctx := context.Background()
	owner := &entities.User{ID: uuid.Must(uuid.NewV7()), TeamID: uuid.Must(uuid.NewV7()), Name: "Owner", Email: "o@t.com"}
	foreigner := &entities.User{ID: uuid.Must(uuid.NewV7()), TeamID: uuid.Must(uuid.NewV7()), Name: "Foreign", Email: "f@t.com"}
	userRepo.users[owner.ID] = owner
	userRepo.users[foreigner.ID] = foreigner

	taskID := uuid.Must(uuid.NewV7())
	taskRepo.tasks[taskID] = &entities.Task{
		ID: taskID, OwnerID: owner.ID, AssigneeID: &owner.ID,
		Status: entities.TaskStatusPending,
	}

	_, err := uc.AssignTask(ctx, appdtos.AssignTaskInput{
		ActorUserID: owner.ID, TaskID: taskID, NewAssigneeID: foreigner.ID,
	})
	require.Error(t, err)
	appErr := apperrors.AsAppError(err)
	require.NotNil(t, appErr)
	assert.Equal(t, constants.ErrCodeBadRequest, appErr.Code)
}

func TestAssignTask_Forbidden(t *testing.T) {
	taskRepo := newMockTaskRepo()
	userRepo := newMockUserRepo()
	taskLogRepo := &mockTaskLogRepo{}
	idemRepo := newMockIdemRepo()

	repos := &mockRepos{
		task: taskRepo, user: userRepo, taskLog: taskLogRepo, tx: &mockTxManager{},
	}
	uc := &taskUsecaseImpl{repos: repos, idemRepo: idemRepo, logger: newLogger()}

	ctx := context.Background()
	owner := &entities.User{ID: uuid.Must(uuid.NewV7()), TeamID: uuid.Must(uuid.NewV7()), Name: "Owner", Email: "o@t.com"}
	stranger := &entities.User{ID: uuid.Must(uuid.NewV7()), TeamID: uuid.Must(uuid.NewV7()), Name: "Stranger", Email: "s@t.com"}
	userRepo.users[owner.ID] = owner
	userRepo.users[stranger.ID] = stranger

	taskID := uuid.Must(uuid.NewV7())
	taskRepo.tasks[taskID] = &entities.Task{
		ID: taskID, OwnerID: owner.ID, AssigneeID: nil,
		Status: entities.TaskStatusPending,
	}

	_, err := uc.AssignTask(ctx, appdtos.AssignTaskInput{
		ActorUserID: stranger.ID, TaskID: taskID, NewAssigneeID: owner.ID,
	})
	assert.Error(t, err)
}

func TestCanAccessTask_Owner(t *testing.T) {
	userID := uuid.Must(uuid.NewV7())
	task := &entities.Task{OwnerID: userID}
	assert.True(t, canAccessTask(task, userID))
}

func TestCanAccessTask_Assignee(t *testing.T) {
	owner := uuid.Must(uuid.NewV7())
	assignee := uuid.Must(uuid.NewV7())
	task := &entities.Task{OwnerID: owner, AssigneeID: &assignee}
	assert.True(t, canAccessTask(task, assignee))
}

func TestCanAccessTask_Neither(t *testing.T) {
	owner := uuid.Must(uuid.NewV7())
	stranger := uuid.Must(uuid.NewV7())
	task := &entities.Task{OwnerID: owner, AssigneeID: nil}
	assert.False(t, canAccessTask(task, stranger))
}

func TestCanAccessTask_DifferentAssignee(t *testing.T) {
	owner := uuid.Must(uuid.NewV7())
	assignee := uuid.Must(uuid.NewV7())
	other := uuid.Must(uuid.NewV7())
	task := &entities.Task{OwnerID: owner, AssigneeID: &assignee}
	assert.False(t, canAccessTask(task, other))
}
