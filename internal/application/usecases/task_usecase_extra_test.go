package usecases

import (
	"context"
	"errors"
	"testing"

	"github.com/gofrs/uuid"

	appdtos "gdcpay-todolist/internal/application/dtos"
	"gdcpay-todolist/internal/domains/entities"
	"gdcpay-todolist/internal/domains/repositories"
	"gdcpay-todolist/shared/constants"
	apperrors "gdcpay-todolist/shared/errors"
)

type errorTaskRepo struct {
	*mockTaskRepo
	findErr error
}

func (r *errorTaskRepo) FindAll(_ context.Context, filter repositories.TaskFilter) repositories.SliceResult[*entities.Task] {
	if r.findErr != nil {
		return repositories.SliceResult[*entities.Task]{Error: r.findErr}
	}
	return r.mockTaskRepo.FindAll(nil, filter)
}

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
	if err == nil {
		t.Error("should fail when TryLock errors")
	}
	appErr := apperrors.AsAppError(err)
	if appErr == nil || appErr.Code != constants.ErrCodeCache {
		t.Errorf("expected CACHE_ERROR, got %v", err)
	}
}

func TestListTasks_RepoError(t *testing.T) {
	taskRepo := &errorTaskRepo{mockTaskRepo: newMockTaskRepo(), findErr: errors.New("db timeout")}

	repos := &mockRepos{
		task: taskRepo, user: newMockUserRepo(), taskLog: &mockTaskLogRepo{}, tx: &mockTxManager{},
	}
	uc := &taskUsecaseImpl{repos: repos, idemRepo: newMockIdemRepo(), logger: newLogger()}

	_, err := uc.ListTasks(context.Background(), appdtos.ListTasksInput{
		UserID: uuid.Must(uuid.NewV7()), Page: 1, Limit: 10,
	})
	if err == nil {
		t.Error("should fail when repo errors")
	}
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
	if err != nil {
		t.Fatalf("assignee should be allowed to update: %v", err)
	}
	if out.Title != "New" {
		t.Error("title not updated")
	}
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
	if err == nil {
		t.Error("assignee should NOT be able to delete")
	}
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
	if err == nil {
		t.Error("should fail when task not found")
	}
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
	if err == nil {
		t.Error("should fail when assignee not found")
	}
	appErr := apperrors.AsAppError(err)
	if appErr == nil || appErr.Code != constants.ErrCodeNotFound {
		t.Errorf("expected NOT_FOUND, got %v", err)
	}
}
