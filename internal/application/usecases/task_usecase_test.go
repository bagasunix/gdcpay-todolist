package usecases

import (
	"context"
	"testing"

	"github.com/gofrs/uuid"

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
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if out.Title != "New Task" {
		t.Errorf("Title = %q, want %q", out.Title, "New Task")
	}
	if out.OwnerID != userID {
		t.Error("OwnerID mismatch")
	}
	if out.Status != string(entities.TaskStatusPending) {
		t.Errorf("Status = %q, want pending", out.Status)
	}

	if len(taskRepo.tasks) != 1 {
		t.Errorf("expected 1 task in repo, got %d", len(taskRepo.tasks))
	}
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
	if err != nil {
		t.Fatalf("first create failed: %v", err)
	}

	count := len(taskRepo.tasks)
	input.Title = "Second"
	out, err := uc.CreateTask(ctx, input)
	if err != nil {
		t.Fatalf("second create failed: %v", err)
	}

	if len(taskRepo.tasks) != count {
		t.Error("idempotent request should not create a new task")
	}
	if out.Title != "First" {
		t.Errorf("should return cached result, got Title = %q", out.Title)
	}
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
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(out.Tasks) != 1 {
		t.Errorf("expected 1 task for user1, got %d", len(out.Tasks))
	}
	if len(out.Tasks) > 0 && out.Tasks[0].Title != "User1 Task" {
		t.Error("wrong task returned")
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
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Title != "My Task" {
		t.Errorf("Title = %q", out.Title)
	}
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
	if err == nil {
		t.Error("stranger should not access task")
	}
	appErr := apperrors.AsAppError(err)
	if appErr == nil || appErr.Code != constants.ErrCodeForbidden {
		t.Errorf("expected FORBIDDEN, got %v", err)
	}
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
	if err != nil {
		t.Fatalf("assignee should access task: %v", err)
	}
	if out.Title != "Shared" {
		t.Error("wrong task")
	}
}

func TestGetTask_NotFound(t *testing.T) {
	uc, _, _, _ := setupTaskUsecase()
	ctx := context.Background()

	_, err := uc.GetTask(ctx, appdtos.GetTaskInput{
		UserID: uuid.Must(uuid.NewV7()), TaskID: uuid.Must(uuid.NewV7()),
	})
	if err == nil {
		t.Error("should return not found")
	}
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
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Title != "New" || out.Description != "New Desc" || out.Status != "done" {
		t.Errorf("fields not updated: %+v", out)
	}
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
	if err == nil {
		t.Error("should fail for invalid status")
	}
	appErr := apperrors.AsAppError(err)
	if appErr == nil || appErr.Code != constants.ErrCodeValidation {
		t.Errorf("expected VALIDATION_ERROR, got %v", err)
	}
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
	if err == nil {
		t.Error("stranger should not update task")
	}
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
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := taskRepo.tasks[taskID]; ok {
		t.Error("task should be deleted")
	}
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
	if err == nil {
		t.Error("non-owner should not delete task")
	}
}

func TestDeleteTask_NotFound(t *testing.T) {
	uc, _, _, _ := setupTaskUsecase()
	ctx := context.Background()

	err := uc.DeleteTask(ctx, appdtos.DeleteTaskInput{
		UserID: uuid.Must(uuid.NewV7()), TaskID: uuid.Must(uuid.NewV7()),
	})
	if err == nil {
		t.Error("should return not found")
	}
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
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.AssigneeID == nil || *out.AssigneeID != assignee.ID {
		t.Error("assignee not updated")
	}
	if len(taskLogRepo.logs) != 1 {
		t.Errorf("expected 1 task log, got %d", len(taskLogRepo.logs))
	}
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
	if err == nil {
		t.Error("should fail when assignee is in different team")
	}
	appErr := apperrors.AsAppError(err)
	if appErr == nil || appErr.Code != constants.ErrCodeBadRequest {
		t.Errorf("expected BAD_REQUEST, got %v", err)
	}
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
	if err == nil {
		t.Error("stranger should not reassign task")
	}
}

func TestCanAccessTask_Owner(t *testing.T) {
	userID := uuid.Must(uuid.NewV7())
	task := &entities.Task{OwnerID: userID}

	if !canAccessTask(task, userID) {
		t.Error("owner should have access")
	}
}

func TestCanAccessTask_Assignee(t *testing.T) {
	owner := uuid.Must(uuid.NewV7())
	assignee := uuid.Must(uuid.NewV7())
	task := &entities.Task{OwnerID: owner, AssigneeID: &assignee}

	if !canAccessTask(task, assignee) {
		t.Error("assignee should have access")
	}
}

func TestCanAccessTask_Neither(t *testing.T) {
	owner := uuid.Must(uuid.NewV7())
	stranger := uuid.Must(uuid.NewV7())
	task := &entities.Task{OwnerID: owner, AssigneeID: nil}

	if canAccessTask(task, stranger) {
		t.Error("stranger should not have access")
	}
}

func TestCanAccessTask_DifferentAssignee(t *testing.T) {
	owner := uuid.Must(uuid.NewV7())
	assignee := uuid.Must(uuid.NewV7())
	other := uuid.Must(uuid.NewV7())
	task := &entities.Task{OwnerID: owner, AssigneeID: &assignee}

	if canAccessTask(task, other) {
		t.Error("non-assigned user should not have access")
	}
}
