package usecases

import (
	"context"
	"time"

	"github.com/bytedance/sonic"
	"github.com/gofrs/uuid"
	"github.com/phuslu/log"

	"gdcpay-todolist/internal/adapters/outbounds/persistence/postgresql"
	appdtos "gdcpay-todolist/internal/applications/dtos"
	"gdcpay-todolist/internal/applications/mappers"
	"gdcpay-todolist/internal/domains/entities"
	"gdcpay-todolist/internal/domains/repositories"
	"gdcpay-todolist/shared/constants"
	apperrors "gdcpay-todolist/shared/errors"
	"gdcpay-todolist/shared/helpers"
)

type TaskUsecase interface {
	CreateTask(ctx context.Context, input appdtos.CreateTaskInput) (appdtos.TaskOutput, error)
	ListTasks(ctx context.Context, input appdtos.ListTasksInput) (appdtos.ListTasksOutput, error)
	GetTask(ctx context.Context, input appdtos.GetTaskInput) (appdtos.TaskOutput, error)
	UpdateTask(ctx context.Context, input appdtos.UpdateTaskInput) (appdtos.TaskOutput, error)
	DeleteTask(ctx context.Context, input appdtos.DeleteTaskInput) error
	AssignTask(ctx context.Context, input appdtos.AssignTaskInput) (appdtos.TaskOutput, error)
}

type taskUsecaseImpl struct {
	repos    postgresql.Repositories
	idemRepo repositories.IdempotencyRepository
	logger   *log.Logger
}

func canAccessTask(task *entities.Task, userID uuid.UUID) bool {
	if task.OwnerID == userID {
		return true
	}
	return task.AssigneeID != nil && *task.AssigneeID == userID
}

func (u *taskUsecaseImpl) CreateTask(ctx context.Context, input appdtos.CreateTaskInput) (appdtos.TaskOutput, error) {
	lockKey := constants.IdempotencyPrefix + input.IdempotencyKey

	acquired, err := u.idemRepo.TryLock(ctx, lockKey, constants.IdempotencyLockTTL)
	if err != nil {
		return appdtos.TaskOutput{}, apperrors.ErrCache(err)
	}
	if !acquired {
		return u.waitForIdempotentTask(ctx, input)
	}
	defer u.idemRepo.Unlock(ctx, lockKey)

	body, statusCode, found, err := u.idemRepo.Lookup(ctx, input.IdempotencyKey)
	if err != nil {
		return appdtos.TaskOutput{}, err
	}
	if found && statusCode == 201 {
		return decodeTaskOutput(body)
	}

	task := &entities.Task{
		ID:          helpers.MustGenerateUUIDV7(),
		OwnerID:     input.UserID,
		AssigneeID:  &input.UserID,
		Title:       input.Title,
		Description: input.Description,
		Status:      entities.TaskStatusPending,
	}
	if err := u.repos.GetTask().Create(ctx, task); err != nil {
		return appdtos.TaskOutput{}, err
	}

	output := mappers.ToTaskOutput(task)
	encoded, err := sonic.Marshal(output)
	if err != nil {
		return appdtos.TaskOutput{}, apperrors.ErrInternal(err)
	}

	if err := u.idemRepo.Cache(ctx, input.IdempotencyKey, 201, encoded, constants.IdempotencyWindow); err != nil {
		return appdtos.TaskOutput{}, err
	}

	return output, nil
}

func (u *taskUsecaseImpl) waitForIdempotentTask(ctx context.Context, input appdtos.CreateTaskInput) (appdtos.TaskOutput, error) {
	const maxAttempts = 20
	const pollInterval = 50 * time.Millisecond

	for i := 0; i < maxAttempts; i++ {
		body, statusCode, found, err := u.idemRepo.Lookup(ctx, input.IdempotencyKey)
		if err != nil {
			return appdtos.TaskOutput{}, err
		}
		if found && statusCode == 201 {
			return decodeTaskOutput(body)
		}
		time.Sleep(pollInterval)
	}
	return appdtos.TaskOutput{}, apperrors.ErrConflict("request with this idempotency key is still being processed")
}

func decodeTaskOutput(body []byte) (appdtos.TaskOutput, error) {
	var output appdtos.TaskOutput
	if err := sonic.Unmarshal(body, &output); err != nil {
		return appdtos.TaskOutput{}, apperrors.ErrInternal(err)
	}
	return output, nil
}

func (u *taskUsecaseImpl) ListTasks(ctx context.Context, input appdtos.ListTasksInput) (appdtos.ListTasksOutput, error) {
	result := u.repos.GetTask().FindAll(ctx, repositories.TaskFilter{
		UserID: input.UserID, Status: input.Status, Search: input.Search, Page: input.Page, Limit: input.Limit,
	})
	if result.Error != nil {
		return appdtos.ListTasksOutput{}, result.Error
	}
	return mappers.ToListTasksOutput(result), nil
}

func (u *taskUsecaseImpl) GetTask(ctx context.Context, input appdtos.GetTaskInput) (appdtos.TaskOutput, error) {
	result := u.repos.GetTask().FindByID(ctx, input.TaskID)
	if result.Error != nil {
		return appdtos.TaskOutput{}, result.Error
	}
	if !canAccessTask(result.Value, input.UserID) {
		return appdtos.TaskOutput{}, apperrors.ErrForbidden("you do not have access to this task")
	}
	return mappers.ToTaskOutput(result.Value), nil
}

func (u *taskUsecaseImpl) UpdateTask(ctx context.Context, input appdtos.UpdateTaskInput) (appdtos.TaskOutput, error) {
	result := u.repos.GetTask().FindByID(ctx, input.TaskID)
	if result.Error != nil {
		return appdtos.TaskOutput{}, result.Error
	}
	task := result.Value
	if !canAccessTask(task, input.UserID) {
		return appdtos.TaskOutput{}, apperrors.ErrForbidden("you do not have access to this task")
	}

	status := entities.TaskStatus(input.Status)
	if !status.IsValid() {
		return appdtos.TaskOutput{}, apperrors.ErrValidation("invalid status", nil)
	}

	task.Title = input.Title
	task.Description = input.Description
	task.Status = status
	if err := u.repos.GetTask().Update(ctx, task); err != nil {
		return appdtos.TaskOutput{}, err
	}
	return mappers.ToTaskOutput(task), nil
}

func (u *taskUsecaseImpl) DeleteTask(ctx context.Context, input appdtos.DeleteTaskInput) error {
	result := u.repos.GetTask().FindByID(ctx, input.TaskID)
	if result.Error != nil {
		return result.Error
	}
	if result.Value.OwnerID != input.UserID {
		return apperrors.ErrForbidden("only the task owner can delete this task")
	}
	return u.repos.GetTask().Delete(ctx, input.TaskID)
}

func (u *taskUsecaseImpl) AssignTask(ctx context.Context, input appdtos.AssignTaskInput) (appdtos.TaskOutput, error) {
	var output appdtos.TaskOutput

	err := u.repos.GetTxManager().WithinTransaction(ctx, func(ctx context.Context) error {
		result := u.repos.GetTask().FindByIDForUpdate(ctx, input.TaskID)
		if result.Error != nil {
			return result.Error
		}
		task := result.Value

		if !canAccessTask(task, input.ActorUserID) {
			return apperrors.ErrForbidden("only the owner or current assignee can reassign this task")
		}

		ownerResult := u.repos.GetUser().FindByID(ctx, task.OwnerID)
		if ownerResult.Error != nil {
			return apperrors.ErrInternal(ownerResult.Error)
		}
		assigneeResult := u.repos.GetUser().FindByID(ctx, input.NewAssigneeID)
		if assigneeResult.Error != nil {
			return apperrors.ErrNotFound("assignee")
		}
		if assigneeResult.Value.TeamID != ownerResult.Value.TeamID {
			return apperrors.ErrBadRequest("assignee must belong to the same team as the task owner")
		}

		fromAssignee := task.AssigneeID
		newAssignee := input.NewAssigneeID
		task.AssigneeID = &newAssignee

		if err := u.repos.GetTask().Update(ctx, task); err != nil {
			return err
		}
		if err := u.repos.GetTaskLog().Create(ctx, &entities.TaskLog{
			ID: helpers.MustGenerateUUIDV7(), TaskID: task.ID, ActorUserID: input.ActorUserID,
			FromAssigneeID: fromAssignee, ToAssigneeID: &newAssignee,
		}); err != nil {
			return err
		}

		output = mappers.ToTaskOutput(task)
		return nil
	})
	if err != nil {
		return appdtos.TaskOutput{}, err
	}

	u.logger.Info().Str("task_id", input.TaskID.String()).Str("assignee_id", input.NewAssigneeID.String()).Msg("notification sent (mocked)")

	return output, nil
}

func NewTaskUsecase(
	repos postgresql.Repositories,
	idemRepo repositories.IdempotencyRepository,
	logger *log.Logger,
) TaskUsecase {
	return &taskUsecaseImpl{
		repos: repos, idemRepo: idemRepo, logger: logger,
	}
}
