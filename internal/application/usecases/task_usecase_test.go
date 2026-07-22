package usecases

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bytedance/sonic"
	"github.com/gofrs/uuid"
	"github.com/phuslu/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gdcpay-todolist/internal/adapters/outbounds/persistence/postgresql"
	appdtos "gdcpay-todolist/internal/application/dtos"
	"gdcpay-todolist/internal/domains/entities"
	"gdcpay-todolist/internal/domains/repositories"
	"gdcpay-todolist/shared/constants"
	apperrors "gdcpay-todolist/shared/errors"
)

type taskMockRepos struct {
	user    repositories.UserRepository
	task    repositories.TaskRepository
	taskLog repositories.TaskLogRepository
	tx      repositories.TxManager
}

func (m *taskMockRepos) GetUser() repositories.UserRepository       { return m.user }
func (m *taskMockRepos) GetTeam() repositories.TeamRepository       { return nil }
func (m *taskMockRepos) GetTask() repositories.TaskRepository       { return m.task }
func (m *taskMockRepos) GetTaskLog() repositories.TaskLogRepository { return m.taskLog }
func (m *taskMockRepos) GetTxManager() repositories.TxManager       { return m.tx }

var _ postgresql.Repositories = (*taskMockRepos)(nil)

type taskMockTaskRepo struct {
	createFn         func(ctx context.Context, task *entities.Task) error
	findByIDFn       func(ctx context.Context, id uuid.UUID) repositories.SingleResult[*entities.Task]
	findByIDForUpdFn func(ctx context.Context, id uuid.UUID) repositories.SingleResult[*entities.Task]
	findAllFn        func(ctx context.Context, filter repositories.TaskFilter) repositories.SliceResult[*entities.Task]
	updateFn         func(ctx context.Context, task *entities.Task) error
	deleteFn         func(ctx context.Context, id uuid.UUID) error
}

func (r *taskMockTaskRepo) Create(ctx context.Context, task *entities.Task) error {
	return r.createFn(ctx, task)
}
func (r *taskMockTaskRepo) FindByID(ctx context.Context, id uuid.UUID) repositories.SingleResult[*entities.Task] {
	return r.findByIDFn(ctx, id)
}
func (r *taskMockTaskRepo) FindByIDForUpdate(ctx context.Context, id uuid.UUID) repositories.SingleResult[*entities.Task] {
	if r.findByIDForUpdFn != nil {
		return r.findByIDForUpdFn(ctx, id)
	}
	return r.findByIDFn(ctx, id)
}
func (r *taskMockTaskRepo) FindAll(ctx context.Context, filter repositories.TaskFilter) repositories.SliceResult[*entities.Task] {
	return r.findAllFn(ctx, filter)
}
func (r *taskMockTaskRepo) Update(ctx context.Context, task *entities.Task) error {
	return r.updateFn(ctx, task)
}
func (r *taskMockTaskRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return r.deleteFn(ctx, id)
}

type taskMockUserRepo struct {
	findByIDFn func(ctx context.Context, id uuid.UUID) repositories.SingleResult[*entities.User]
}

func (r *taskMockUserRepo) Create(ctx context.Context, user *entities.User) error {
	return nil
}
func (r *taskMockUserRepo) FindByEmail(ctx context.Context, email string) repositories.SingleResult[*entities.User] {
	return repositories.SingleResult[*entities.User]{}
}
func (r *taskMockUserRepo) FindByID(ctx context.Context, id uuid.UUID) repositories.SingleResult[*entities.User] {
	return r.findByIDFn(ctx, id)
}

type taskMockTaskLogRepo struct {
	createFn func(ctx context.Context, log *entities.TaskLog) error
}

func (r *taskMockTaskLogRepo) Create(ctx context.Context, log *entities.TaskLog) error {
	if r.createFn != nil {
		return r.createFn(ctx, log)
	}
	return nil
}

type taskMockTxManager struct {
	withinTxnFn func(ctx context.Context, fn func(ctx context.Context) error) error
}

func (m *taskMockTxManager) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	if m.withinTxnFn != nil {
		return m.withinTxnFn(ctx, fn)
	}
	return fn(ctx)
}

type taskMockIdemRepo struct {
	tryLockFn func(ctx context.Context, key string, ttl time.Duration) (bool, error)
	unlockFn  func(ctx context.Context, key string) error
	lookupFn  func(ctx context.Context, key string) ([]byte, int, bool, error)
	cacheFn   func(ctx context.Context, key string, statusCode int, body []byte, ttl time.Duration) error
}

func (r *taskMockIdemRepo) TryLock(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	return r.tryLockFn(ctx, key, ttl)
}
func (r *taskMockIdemRepo) Unlock(ctx context.Context, key string) error {
	if r.unlockFn != nil {
		return r.unlockFn(ctx, key)
	}
	return nil
}
func (r *taskMockIdemRepo) Lookup(ctx context.Context, key string) ([]byte, int, bool, error) {
	return r.lookupFn(ctx, key)
}
func (r *taskMockIdemRepo) Cache(ctx context.Context, key string, statusCode int, body []byte, ttl time.Duration) error {
	if r.cacheFn != nil {
		return r.cacheFn(ctx, key, statusCode, body, ttl)
	}
	return nil
}

func taskDiscardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func taskNewLogger() *log.Logger {
	return &log.Logger{}
}

func TestCreateTask_Success(t *testing.T) {
	created := make(map[uuid.UUID]*entities.Task)

	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{
			task: &taskMockTaskRepo{
				createFn: func(_ context.Context, task *entities.Task) error {
					created[task.ID] = task
					return nil
				},
			},
		},
		idemRepo: &taskMockIdemRepo{
			tryLockFn: func(_ context.Context, _ string, _ time.Duration) (bool, error) { return true, nil },
			lookupFn:  func(_ context.Context, _ string) ([]byte, int, bool, error) { return nil, 0, false, nil },
		},
		logger: taskNewLogger(),
	}

	userID := uuid.Must(uuid.NewV7())
	out, err := uc.CreateTask(context.Background(), appdtos.CreateTaskInput{
		IdempotencyKey: uuid.Must(uuid.NewV7()).String(),
		UserID:         userID, Title: "New Task", Description: "Desc",
	})
	require.NoError(t, err)
	assert.Equal(t, "New Task", out.Title)
	assert.Equal(t, userID, out.OwnerID)
	assert.Equal(t, string(entities.TaskStatusPending), out.Status)
	assert.Len(t, created, 1)
}

func TestCreateTask_Idempotent_CacheHit(t *testing.T) {
	taskID := uuid.Must(uuid.NewV7())
	userID := uuid.Must(uuid.NewV7())
	key := uuid.Must(uuid.NewV7()).String()

	cached := &appdtos.TaskOutput{ID: taskID, Title: "First", OwnerID: userID, Status: "pending"}
	body, _ := sonic.Marshal(cached)

	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{
			task: &taskMockTaskRepo{
				createFn: func(_ context.Context, _ *entities.Task) error {
					t.Fatal("should not create task on cache hit")
					return nil
				},
			},
		},
		idemRepo: &taskMockIdemRepo{
			tryLockFn: func(_ context.Context, _ string, _ time.Duration) (bool, error) { return true, nil },
			lookupFn:  func(_ context.Context, _ string) ([]byte, int, bool, error) { return body, 201, true, nil },
		},
		logger: taskNewLogger(),
	}

	out, err := uc.CreateTask(context.Background(), appdtos.CreateTaskInput{
		IdempotencyKey: key, UserID: userID, Title: "Second",
	})
	require.NoError(t, err)
	assert.Equal(t, "First", out.Title)
}

func TestCreateTask_TryLockError(t *testing.T) {
	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{},
		idemRepo: &taskMockIdemRepo{
			tryLockFn: func(_ context.Context, _ string, _ time.Duration) (bool, error) {
				return false, errors.New("redis down")
			},
		},
		logger: taskNewLogger(),
	}

	_, err := uc.CreateTask(context.Background(), appdtos.CreateTaskInput{
		IdempotencyKey: "k", UserID: uuid.Must(uuid.NewV7()), Title: "T",
	})
	require.Error(t, err)
	appErr := apperrors.AsAppError(err)
	require.NotNil(t, appErr)
	assert.Equal(t, constants.ErrCodeCache, appErr.Code)
}

func TestCreateTask_Concurrent_Idempotency(t *testing.T) {
	var createCount int32
	key := uuid.Must(uuid.NewV7()).String()
	var lockHeld int32

	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{
			task: &taskMockTaskRepo{
				createFn: func(_ context.Context, task *entities.Task) error {
					atomic.AddInt32(&createCount, 1)
					return nil
				},
			},
		},
		idemRepo: &taskMockIdemRepo{
			tryLockFn: func(_ context.Context, _ string, _ time.Duration) (bool, error) {
				return atomic.CompareAndSwapInt32(&lockHeld, 0, 1), nil
			},
			lookupFn: func(_ context.Context, _ string) ([]byte, int, bool, error) {
				return nil, 0, false, nil
			},
			cacheFn: func(_ context.Context, _ string, _ int, _ []byte, _ time.Duration) error {
				return nil
			},
		},
		logger: taskNewLogger(),
	}

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			uc.CreateTask(context.Background(), appdtos.CreateTaskInput{
				IdempotencyKey: key, UserID: uuid.Must(uuid.NewV7()), Title: "T",
			})
		}()
	}
	wg.Wait()
	assert.Equal(t, int32(1), atomic.LoadInt32(&createCount))
}

func TestListTasks_FiltersByUser(t *testing.T) {
	user1 := uuid.Must(uuid.NewV7())
	user2 := uuid.Must(uuid.NewV7())
	task1 := &entities.Task{ID: uuid.Must(uuid.NewV7()), OwnerID: user1, Title: "User1 Task", Status: entities.TaskStatusPending}

	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{
			task: &taskMockTaskRepo{
				findAllFn: func(_ context.Context, filter repositories.TaskFilter) repositories.SliceResult[*entities.Task] {
					if filter.UserID == user1 {
						return repositories.SliceResult[*entities.Task]{Value: []*entities.Task{task1}}
					}
					return repositories.SliceResult[*entities.Task]{Value: nil}
				},
			},
		},
		idemRepo: &taskMockIdemRepo{},
		logger:   taskNewLogger(),
	}

	out, err := uc.ListTasks(context.Background(), appdtos.ListTasksInput{UserID: user1, Page: 1, Limit: 10})
	require.NoError(t, err)
	assert.Len(t, out.Tasks, 1)
	assert.Equal(t, "User1 Task", out.Tasks[0].Title)

	_ = user2
}

func TestListTasks_RepoError(t *testing.T) {
	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{
			task: &taskMockTaskRepo{
				findAllFn: func(_ context.Context, _ repositories.TaskFilter) repositories.SliceResult[*entities.Task] {
					return repositories.SliceResult[*entities.Task]{Error: errors.New("db timeout")}
				},
			},
		},
		idemRepo: &taskMockIdemRepo{},
		logger:   taskNewLogger(),
	}

	_, err := uc.ListTasks(context.Background(), appdtos.ListTasksInput{
		UserID: uuid.Must(uuid.NewV7()), Page: 1, Limit: 10,
	})
	assert.Error(t, err)
}

func TestGetTask_Authorized(t *testing.T) {
	userID := uuid.Must(uuid.NewV7())
	taskID := uuid.Must(uuid.NewV7())

	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{
			task: &taskMockTaskRepo{
				findByIDFn: func(_ context.Context, _ uuid.UUID) repositories.SingleResult[*entities.Task] {
					return repositories.SingleResult[*entities.Task]{Value: &entities.Task{
						ID: taskID, OwnerID: userID, Title: "My Task", Status: entities.TaskStatusPending,
					}}
				},
			},
		},
		idemRepo: &taskMockIdemRepo{},
		logger:   taskNewLogger(),
	}

	out, err := uc.GetTask(context.Background(), appdtos.GetTaskInput{UserID: userID, TaskID: taskID})
	require.NoError(t, err)
	assert.Equal(t, "My Task", out.Title)
}

func TestGetTask_Forbidden(t *testing.T) {
	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{
			task: &taskMockTaskRepo{
				findByIDFn: func(_ context.Context, _ uuid.UUID) repositories.SingleResult[*entities.Task] {
					return repositories.SingleResult[*entities.Task]{Value: &entities.Task{
						ID: uuid.Must(uuid.NewV7()), OwnerID: uuid.Must(uuid.NewV7()), Status: entities.TaskStatusPending,
					}}
				},
			},
		},
		idemRepo: &taskMockIdemRepo{},
		logger:   taskNewLogger(),
	}

	_, err := uc.GetTask(context.Background(), appdtos.GetTaskInput{
		UserID: uuid.Must(uuid.NewV7()), TaskID: uuid.Must(uuid.NewV7()),
	})
	require.Error(t, err)
	appErr := apperrors.AsAppError(err)
	require.NotNil(t, appErr)
	assert.Equal(t, constants.ErrCodeForbidden, appErr.Code)
}

func TestGetTask_AssigneeCanAccess(t *testing.T) {
	owner := uuid.Must(uuid.NewV7())
	assignee := uuid.Must(uuid.NewV7())
	taskID := uuid.Must(uuid.NewV7())

	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{
			task: &taskMockTaskRepo{
				findByIDFn: func(_ context.Context, _ uuid.UUID) repositories.SingleResult[*entities.Task] {
					return repositories.SingleResult[*entities.Task]{Value: &entities.Task{
						ID: taskID, OwnerID: owner, AssigneeID: &assignee,
						Title: "Shared", Status: entities.TaskStatusPending,
					}}
				},
			},
		},
		idemRepo: &taskMockIdemRepo{},
		logger:   taskNewLogger(),
	}

	out, err := uc.GetTask(context.Background(), appdtos.GetTaskInput{UserID: assignee, TaskID: taskID})
	require.NoError(t, err)
	assert.Equal(t, "Shared", out.Title)
}

func TestGetTask_NotFound(t *testing.T) {
	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{
			task: &taskMockTaskRepo{
				findByIDFn: func(_ context.Context, _ uuid.UUID) repositories.SingleResult[*entities.Task] {
					return repositories.SingleResult[*entities.Task]{Error: apperrors.ErrNotFound("task")}
				},
			},
		},
		idemRepo: &taskMockIdemRepo{},
		logger:   taskNewLogger(),
	}

	_, err := uc.GetTask(context.Background(), appdtos.GetTaskInput{
		UserID: uuid.Must(uuid.NewV7()), TaskID: uuid.Must(uuid.NewV7()),
	})
	assert.Error(t, err)
}

func TestUpdateTask_Success(t *testing.T) {
	userID := uuid.Must(uuid.NewV7())
	taskID := uuid.Must(uuid.NewV7())

	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{
			task: &taskMockTaskRepo{
				findByIDFn: func(_ context.Context, _ uuid.UUID) repositories.SingleResult[*entities.Task] {
					return repositories.SingleResult[*entities.Task]{Value: &entities.Task{
						ID: taskID, OwnerID: userID, Title: "Old", Description: "Old Desc",
						Status: entities.TaskStatusPending,
					}}
				},
				updateFn: func(_ context.Context, _ *entities.Task) error { return nil },
			},
		},
		idemRepo: &taskMockIdemRepo{},
		logger:   taskNewLogger(),
	}

	out, err := uc.UpdateTask(context.Background(), appdtos.UpdateTaskInput{
		UserID: userID, TaskID: taskID,
		Title: "New", Description: "New Desc", Status: "done",
	})
	require.NoError(t, err)
	assert.Equal(t, "New", out.Title)
	assert.Equal(t, "New Desc", out.Description)
	assert.Equal(t, "done", out.Status)
}

func TestUpdateTask_InvalidStatus(t *testing.T) {
	userID := uuid.Must(uuid.NewV7())

	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{
			task: &taskMockTaskRepo{
				findByIDFn: func(_ context.Context, _ uuid.UUID) repositories.SingleResult[*entities.Task] {
					return repositories.SingleResult[*entities.Task]{Value: &entities.Task{
						ID: uuid.Must(uuid.NewV7()), OwnerID: userID, Status: entities.TaskStatusPending,
					}}
				},
			},
		},
		idemRepo: &taskMockIdemRepo{},
		logger:   taskNewLogger(),
	}

	_, err := uc.UpdateTask(context.Background(), appdtos.UpdateTaskInput{
		UserID: userID, TaskID: uuid.Must(uuid.NewV7()), Status: "invalid",
	})
	require.Error(t, err)
	appErr := apperrors.AsAppError(err)
	require.NotNil(t, appErr)
	assert.Equal(t, constants.ErrCodeValidation, appErr.Code)
}

func TestUpdateTask_Forbidden(t *testing.T) {
	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{
			task: &taskMockTaskRepo{
				findByIDFn: func(_ context.Context, _ uuid.UUID) repositories.SingleResult[*entities.Task] {
					return repositories.SingleResult[*entities.Task]{Value: &entities.Task{
						ID: uuid.Must(uuid.NewV7()), OwnerID: uuid.Must(uuid.NewV7()), Status: entities.TaskStatusPending,
					}}
				},
			},
		},
		idemRepo: &taskMockIdemRepo{},
		logger:   taskNewLogger(),
	}

	_, err := uc.UpdateTask(context.Background(), appdtos.UpdateTaskInput{
		UserID: uuid.Must(uuid.NewV7()), TaskID: uuid.Must(uuid.NewV7()), Status: "done",
	})
	assert.Error(t, err)
}

func TestUpdateTask_Forbidden_AssigneeAllowed(t *testing.T) {
	owner := uuid.Must(uuid.NewV7())
	assignee := uuid.Must(uuid.NewV7())
	taskID := uuid.Must(uuid.NewV7())

	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{
			task: &taskMockTaskRepo{
				findByIDFn: func(_ context.Context, _ uuid.UUID) repositories.SingleResult[*entities.Task] {
					return repositories.SingleResult[*entities.Task]{Value: &entities.Task{
						ID: taskID, OwnerID: owner, AssigneeID: &assignee,
						Title: "T", Description: "D", Status: entities.TaskStatusPending,
					}}
				},
				updateFn: func(_ context.Context, _ *entities.Task) error { return nil },
			},
		},
		idemRepo: &taskMockIdemRepo{},
		logger:   taskNewLogger(),
	}

	out, err := uc.UpdateTask(context.Background(), appdtos.UpdateTaskInput{
		UserID: assignee, TaskID: taskID, Title: "New", Status: "done",
	})
	require.NoError(t, err)
	assert.Equal(t, "New", out.Title)
}

func TestDeleteTask_Success(t *testing.T) {
	owner := uuid.Must(uuid.NewV7())
	taskID := uuid.Must(uuid.NewV7())
	deleted := false

	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{
			task: &taskMockTaskRepo{
				findByIDFn: func(_ context.Context, _ uuid.UUID) repositories.SingleResult[*entities.Task] {
					return repositories.SingleResult[*entities.Task]{Value: &entities.Task{
						ID: taskID, OwnerID: owner, Title: "Delete Me",
					}}
				},
				deleteFn: func(_ context.Context, _ uuid.UUID) error { deleted = true; return nil },
			},
		},
		idemRepo: &taskMockIdemRepo{},
		logger:   taskNewLogger(),
	}

	err := uc.DeleteTask(context.Background(), appdtos.DeleteTaskInput{UserID: owner, TaskID: taskID})
	require.NoError(t, err)
	assert.True(t, deleted)
}

func TestDeleteTask_Forbidden(t *testing.T) {
	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{
			task: &taskMockTaskRepo{
				findByIDFn: func(_ context.Context, _ uuid.UUID) repositories.SingleResult[*entities.Task] {
					return repositories.SingleResult[*entities.Task]{Value: &entities.Task{
						ID: uuid.Must(uuid.NewV7()), OwnerID: uuid.Must(uuid.NewV7()), Title: "Protected",
					}}
				},
			},
		},
		idemRepo: &taskMockIdemRepo{},
		logger:   taskNewLogger(),
	}

	err := uc.DeleteTask(context.Background(), appdtos.DeleteTaskInput{
		UserID: uuid.Must(uuid.NewV7()), TaskID: uuid.Must(uuid.NewV7()),
	})
	assert.Error(t, err)
}

func TestDeleteTask_Forbidden_AssigneeCannotDelete(t *testing.T) {
	owner := uuid.Must(uuid.NewV7())
	assignee := uuid.Must(uuid.NewV7())
	taskID := uuid.Must(uuid.NewV7())

	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{
			task: &taskMockTaskRepo{
				findByIDFn: func(_ context.Context, _ uuid.UUID) repositories.SingleResult[*entities.Task] {
					return repositories.SingleResult[*entities.Task]{Value: &entities.Task{
						ID: taskID, OwnerID: owner, AssigneeID: &assignee, Title: "T",
					}}
				},
			},
		},
		idemRepo: &taskMockIdemRepo{},
		logger:   taskNewLogger(),
	}

	err := uc.DeleteTask(context.Background(), appdtos.DeleteTaskInput{UserID: assignee, TaskID: taskID})
	assert.Error(t, err)
}

func TestDeleteTask_NotFound(t *testing.T) {
	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{
			task: &taskMockTaskRepo{
				findByIDFn: func(_ context.Context, _ uuid.UUID) repositories.SingleResult[*entities.Task] {
					return repositories.SingleResult[*entities.Task]{Error: apperrors.ErrNotFound("task")}
				},
			},
		},
		idemRepo: &taskMockIdemRepo{},
		logger:   taskNewLogger(),
	}

	err := uc.DeleteTask(context.Background(), appdtos.DeleteTaskInput{
		UserID: uuid.Must(uuid.NewV7()), TaskID: uuid.Must(uuid.NewV7()),
	})
	assert.Error(t, err)
}

func TestAssignTask_SameTeam(t *testing.T) {
	teamID := uuid.Must(uuid.NewV7())
	owner := &entities.User{ID: uuid.Must(uuid.NewV7()), TeamID: teamID, Name: "Owner", Email: "o@t.com"}
	assignee := &entities.User{ID: uuid.Must(uuid.NewV7()), TeamID: teamID, Name: "Assignee", Email: "a@t.com"}
	taskID := uuid.Must(uuid.NewV7())

	var taskLogCreated *entities.TaskLog

	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{
			task: &taskMockTaskRepo{
				findByIDForUpdFn: func(_ context.Context, _ uuid.UUID) repositories.SingleResult[*entities.Task] {
					return repositories.SingleResult[*entities.Task]{Value: &entities.Task{
						ID: taskID, OwnerID: owner.ID, AssigneeID: &owner.ID,
						Title: "Reassign", Status: entities.TaskStatusPending,
					}}
				},
				updateFn: func(_ context.Context, _ *entities.Task) error { return nil },
			},
			user: &taskMockUserRepo{
				findByIDFn: func(_ context.Context, id uuid.UUID) repositories.SingleResult[*entities.User] {
					if id == owner.ID {
						return repositories.SingleResult[*entities.User]{Value: owner}
					}
					return repositories.SingleResult[*entities.User]{Value: assignee}
				},
			},
			taskLog: &taskMockTaskLogRepo{
				createFn: func(_ context.Context, tl *entities.TaskLog) error {
					taskLogCreated = tl
					return nil
				},
			},
			tx: &taskMockTxManager{},
		},
		idemRepo: &taskMockIdemRepo{},
		logger:   taskNewLogger(),
	}

	out, err := uc.AssignTask(context.Background(), appdtos.AssignTaskInput{
		ActorUserID: owner.ID, TaskID: taskID, NewAssigneeID: assignee.ID,
	})
	require.NoError(t, err)
	require.NotNil(t, out.AssigneeID)
	assert.Equal(t, assignee.ID, *out.AssigneeID)
	require.NotNil(t, taskLogCreated)
	assert.Equal(t, taskID, taskLogCreated.TaskID)
}

func TestAssignTask_DifferentTeam(t *testing.T) {
	owner := &entities.User{ID: uuid.Must(uuid.NewV7()), TeamID: uuid.Must(uuid.NewV7()), Name: "Owner", Email: "o@t.com"}
	foreigner := &entities.User{ID: uuid.Must(uuid.NewV7()), TeamID: uuid.Must(uuid.NewV7()), Name: "Foreign", Email: "f@t.com"}
	taskID := uuid.Must(uuid.NewV7())

	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{
			task: &taskMockTaskRepo{
				findByIDForUpdFn: func(_ context.Context, _ uuid.UUID) repositories.SingleResult[*entities.Task] {
					return repositories.SingleResult[*entities.Task]{Value: &entities.Task{
						ID: taskID, OwnerID: owner.ID, AssigneeID: &owner.ID, Status: entities.TaskStatusPending,
					}}
				},
			},
			user: &taskMockUserRepo{
				findByIDFn: func(_ context.Context, id uuid.UUID) repositories.SingleResult[*entities.User] {
					if id == owner.ID {
						return repositories.SingleResult[*entities.User]{Value: owner}
					}
					return repositories.SingleResult[*entities.User]{Value: foreigner}
				},
			},
			taskLog: &taskMockTaskLogRepo{},
			tx:      &taskMockTxManager{},
		},
		idemRepo: &taskMockIdemRepo{},
		logger:   taskNewLogger(),
	}

	_, err := uc.AssignTask(context.Background(), appdtos.AssignTaskInput{
		ActorUserID: owner.ID, TaskID: taskID, NewAssigneeID: foreigner.ID,
	})
	require.Error(t, err)
	appErr := apperrors.AsAppError(err)
	require.NotNil(t, appErr)
	assert.Equal(t, constants.ErrCodeBadRequest, appErr.Code)
}

func TestAssignTask_Forbidden(t *testing.T) {
	owner := &entities.User{ID: uuid.Must(uuid.NewV7()), TeamID: uuid.Must(uuid.NewV7()), Name: "Owner", Email: "o@t.com"}
	stranger := &entities.User{ID: uuid.Must(uuid.NewV7()), TeamID: uuid.Must(uuid.NewV7()), Name: "Stranger", Email: "s@t.com"}

	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{
			task: &taskMockTaskRepo{
				findByIDForUpdFn: func(_ context.Context, _ uuid.UUID) repositories.SingleResult[*entities.Task] {
					return repositories.SingleResult[*entities.Task]{Value: &entities.Task{
						ID: uuid.Must(uuid.NewV7()), OwnerID: owner.ID, AssigneeID: nil, Status: entities.TaskStatusPending,
					}}
				},
			},
			user: &taskMockUserRepo{
				findByIDFn: func(_ context.Context, _ uuid.UUID) repositories.SingleResult[*entities.User] {
					return repositories.SingleResult[*entities.User]{Value: owner}
				},
			},
			taskLog: &taskMockTaskLogRepo{},
			tx:      &taskMockTxManager{},
		},
		idemRepo: &taskMockIdemRepo{},
		logger:   taskNewLogger(),
	}

	_, err := uc.AssignTask(context.Background(), appdtos.AssignTaskInput{
		ActorUserID: stranger.ID, TaskID: uuid.Must(uuid.NewV7()), NewAssigneeID: owner.ID,
	})
	assert.Error(t, err)
}

func TestAssignTask_TaskNotFound(t *testing.T) {
	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{
			task: &taskMockTaskRepo{
				findByIDForUpdFn: func(_ context.Context, _ uuid.UUID) repositories.SingleResult[*entities.Task] {
					return repositories.SingleResult[*entities.Task]{Error: apperrors.ErrNotFound("task")}
				},
			},
			user:    &taskMockUserRepo{},
			taskLog: &taskMockTaskLogRepo{},
			tx:      &taskMockTxManager{},
		},
		idemRepo: &taskMockIdemRepo{},
		logger:   taskNewLogger(),
	}

	_, err := uc.AssignTask(context.Background(), appdtos.AssignTaskInput{
		ActorUserID: uuid.Must(uuid.NewV7()), TaskID: uuid.Must(uuid.NewV7()), NewAssigneeID: uuid.Must(uuid.NewV7()),
	})
	assert.Error(t, err)
}

func TestAssignTask_AssigneeNotFound(t *testing.T) {
	owner := &entities.User{ID: uuid.Must(uuid.NewV7()), TeamID: uuid.Must(uuid.NewV7()), Name: "O", Email: "o@t.com"}

	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{
			task: &taskMockTaskRepo{
				findByIDForUpdFn: func(_ context.Context, _ uuid.UUID) repositories.SingleResult[*entities.Task] {
					return repositories.SingleResult[*entities.Task]{Value: &entities.Task{
						ID: uuid.Must(uuid.NewV7()), OwnerID: owner.ID, AssigneeID: &owner.ID, Status: entities.TaskStatusPending,
					}}
				},
			},
			user: &taskMockUserRepo{
				findByIDFn: func(_ context.Context, id uuid.UUID) repositories.SingleResult[*entities.User] {
					if id == owner.ID {
						return repositories.SingleResult[*entities.User]{Value: owner}
					}
					return repositories.SingleResult[*entities.User]{Error: apperrors.ErrNotFound("user")}
				},
			},
			taskLog: &taskMockTaskLogRepo{},
			tx:      &taskMockTxManager{},
		},
		idemRepo: &taskMockIdemRepo{},
		logger:   taskNewLogger(),
	}

	_, err := uc.AssignTask(context.Background(), appdtos.AssignTaskInput{
		ActorUserID: owner.ID, TaskID: uuid.Must(uuid.NewV7()), NewAssigneeID: uuid.Must(uuid.NewV7()),
	})
	require.Error(t, err)
	appErr := apperrors.AsAppError(err)
	require.NotNil(t, appErr)
	assert.Equal(t, constants.ErrCodeNotFound, appErr.Code)
}

func TestCanAccessTask_Owner(t *testing.T) {
	userID := uuid.Must(uuid.NewV7())
	assert.True(t, canAccessTask(&entities.Task{OwnerID: userID}, userID))
}

func TestCanAccessTask_Assignee(t *testing.T) {
	owner := uuid.Must(uuid.NewV7())
	assignee := uuid.Must(uuid.NewV7())
	assert.True(t, canAccessTask(&entities.Task{OwnerID: owner, AssigneeID: &assignee}, assignee))
}

func TestCanAccessTask_Neither(t *testing.T) {
	owner := uuid.Must(uuid.NewV7())
	stranger := uuid.Must(uuid.NewV7())
	assert.False(t, canAccessTask(&entities.Task{OwnerID: owner}, stranger))
}

func TestCanAccessTask_DifferentAssignee(t *testing.T) {
	owner := uuid.Must(uuid.NewV7())
	assignee := uuid.Must(uuid.NewV7())
	other := uuid.Must(uuid.NewV7())
	assert.False(t, canAccessTask(&entities.Task{OwnerID: owner, AssigneeID: &assignee}, other))
}

func TestCreateTask_LookupError(t *testing.T) {
	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{},
		idemRepo: &taskMockIdemRepo{
			tryLockFn: func(_ context.Context, _ string, _ time.Duration) (bool, error) { return true, nil },
			lookupFn: func(_ context.Context, _ string) ([]byte, int, bool, error) {
				return nil, 0, false, errors.New("redis lookup failed")
			},
		},
		logger: taskNewLogger(),
	}

	_, err := uc.CreateTask(context.Background(), appdtos.CreateTaskInput{
		IdempotencyKey: uuid.Must(uuid.NewV7()).String(),
		UserID:         uuid.Must(uuid.NewV7()), Title: "T",
	})
	require.Error(t, err)
}

func TestCreateTask_CreateRepoError(t *testing.T) {
	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{
			task: &taskMockTaskRepo{
				createFn: func(_ context.Context, _ *entities.Task) error {
					return apperrors.ErrDatabase(errors.New("constraint violation"))
				},
			},
		},
		idemRepo: &taskMockIdemRepo{
			tryLockFn: func(_ context.Context, _ string, _ time.Duration) (bool, error) { return true, nil },
			lookupFn:  func(_ context.Context, _ string) ([]byte, int, bool, error) { return nil, 0, false, nil },
		},
		logger: taskNewLogger(),
	}

	_, err := uc.CreateTask(context.Background(), appdtos.CreateTaskInput{
		IdempotencyKey: uuid.Must(uuid.NewV7()).String(),
		UserID:         uuid.Must(uuid.NewV7()), Title: "T",
	})
	require.Error(t, err)
}

func TestCreateTask_CacheStoreError(t *testing.T) {
	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{
			task: &taskMockTaskRepo{
				createFn: func(_ context.Context, _ *entities.Task) error { return nil },
			},
		},
		idemRepo: &taskMockIdemRepo{
			tryLockFn: func(_ context.Context, _ string, _ time.Duration) (bool, error) { return true, nil },
			lookupFn:  func(_ context.Context, _ string) ([]byte, int, bool, error) { return nil, 0, false, nil },
			cacheFn:   func(_ context.Context, _ string, _ int, _ []byte, _ time.Duration) error { return errors.New("cache write failed") },
		},
		logger: taskNewLogger(),
	}

	_, err := uc.CreateTask(context.Background(), appdtos.CreateTaskInput{
		IdempotencyKey: uuid.Must(uuid.NewV7()).String(),
		UserID:         uuid.Must(uuid.NewV7()), Title: "T",
	})
	require.Error(t, err)
}

func TestDecodeTaskOutput_InvalidJSON(t *testing.T) {
	_, err := decodeTaskOutput([]byte("{invalid json"))
	require.Error(t, err)
	appErr := apperrors.AsAppError(err)
	require.NotNil(t, appErr)
	assert.Equal(t, constants.ErrCodeInternal, appErr.Code)
}

func TestDecodeTaskOutput_ValidJSON(t *testing.T) {
	id := uuid.Must(uuid.NewV7())
	body, _ := sonic.Marshal(&appdtos.TaskOutput{ID: id, Title: "Decoded"})
	out, err := decodeTaskOutput(body)
	require.NoError(t, err)
	assert.Equal(t, "Decoded", out.Title)
	assert.Equal(t, id, out.ID)
}

func TestCreateTask_WaitForIdempotentTask_LookupError(t *testing.T) {
	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{},
		idemRepo: &taskMockIdemRepo{
			tryLockFn: func(_ context.Context, _ string, _ time.Duration) (bool, error) { return false, nil },
			lookupFn: func(_ context.Context, _ string) ([]byte, int, bool, error) {
				return nil, 0, false, errors.New("connection reset")
			},
		},
		logger: taskNewLogger(),
	}

	_, err := uc.CreateTask(context.Background(), appdtos.CreateTaskInput{
		IdempotencyKey: uuid.Must(uuid.NewV7()).String(),
		UserID:         uuid.Must(uuid.NewV7()), Title: "T",
	})
	require.Error(t, err)
}

func TestCreateTask_WaitForIdempotentTask_Timeout(t *testing.T) {
	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{},
		idemRepo: &taskMockIdemRepo{
			tryLockFn: func(_ context.Context, _ string, _ time.Duration) (bool, error) { return false, nil },
			lookupFn:  func(_ context.Context, _ string) ([]byte, int, bool, error) { return nil, 0, false, nil },
		},
		logger: taskNewLogger(),
	}

	_, err := uc.CreateTask(context.Background(), appdtos.CreateTaskInput{
		IdempotencyKey: uuid.Must(uuid.NewV7()).String(),
		UserID:         uuid.Must(uuid.NewV7()), Title: "T",
	})
	require.Error(t, err)
	appErr := apperrors.AsAppError(err)
	require.NotNil(t, appErr)
	assert.Equal(t, constants.ErrCodeConflict, appErr.Code)
}

func TestUpdateTask_RepoFindError(t *testing.T) {
	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{
			task: &taskMockTaskRepo{
				findByIDFn: func(_ context.Context, _ uuid.UUID) repositories.SingleResult[*entities.Task] {
					return repositories.SingleResult[*entities.Task]{Error: errors.New("db timeout")}
				},
			},
		},
		idemRepo: &taskMockIdemRepo{},
		logger:   taskNewLogger(),
	}

	_, err := uc.UpdateTask(context.Background(), appdtos.UpdateTaskInput{
		UserID: uuid.Must(uuid.NewV7()), TaskID: uuid.Must(uuid.NewV7()),
		Title: "T", Status: "done",
	})
	assert.Error(t, err)
}

func TestUpdateTask_RepoUpdateError(t *testing.T) {
	userID := uuid.Must(uuid.NewV7())
	taskID := uuid.Must(uuid.NewV7())

	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{
			task: &taskMockTaskRepo{
				findByIDFn: func(_ context.Context, _ uuid.UUID) repositories.SingleResult[*entities.Task] {
					return repositories.SingleResult[*entities.Task]{Value: &entities.Task{
						ID: taskID, OwnerID: userID, Title: "Old", Status: entities.TaskStatusPending,
					}}
				},
				updateFn: func(_ context.Context, _ *entities.Task) error {
					return errors.New("update failed")
				},
			},
		},
		idemRepo: &taskMockIdemRepo{},
		logger:   taskNewLogger(),
	}

	_, err := uc.UpdateTask(context.Background(), appdtos.UpdateTaskInput{
		UserID: userID, TaskID: taskID, Title: "New", Status: "done",
	})
	assert.Error(t, err)
}

func TestAssignTask_OwnerNotFoundError(t *testing.T) {
	owner := &entities.User{ID: uuid.Must(uuid.NewV7()), TeamID: uuid.Must(uuid.NewV7())}
	assignee := &entities.User{ID: uuid.Must(uuid.NewV7()), TeamID: uuid.Must(uuid.NewV7())}

	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{
			task: &taskMockTaskRepo{
				findByIDForUpdFn: func(_ context.Context, _ uuid.UUID) repositories.SingleResult[*entities.Task] {
					return repositories.SingleResult[*entities.Task]{Value: &entities.Task{
						ID: uuid.Must(uuid.NewV7()), OwnerID: owner.ID, AssigneeID: &owner.ID,
						Status: entities.TaskStatusPending,
					}}
				},
			},
			user: &taskMockUserRepo{
				findByIDFn: func(_ context.Context, _ uuid.UUID) repositories.SingleResult[*entities.User] {
					return repositories.SingleResult[*entities.User]{Error: errors.New("owner not found")}
				},
			},
			taskLog: &taskMockTaskLogRepo{},
			tx:      &taskMockTxManager{},
		},
		idemRepo: &taskMockIdemRepo{},
		logger:   taskNewLogger(),
	}

	_, err := uc.AssignTask(context.Background(), appdtos.AssignTaskInput{
		ActorUserID: owner.ID, TaskID: uuid.Must(uuid.NewV7()), NewAssigneeID: assignee.ID,
	})
	assert.Error(t, err)
}

func TestAssignTask_TaskUpdateError(t *testing.T) {
	teamID := uuid.Must(uuid.NewV7())
	owner := &entities.User{ID: uuid.Must(uuid.NewV7()), TeamID: teamID, Name: "Owner", Email: "o@t.com"}
	assignee := &entities.User{ID: uuid.Must(uuid.NewV7()), TeamID: teamID, Name: "Assignee", Email: "a@t.com"}
	taskID := uuid.Must(uuid.NewV7())

	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{
			task: &taskMockTaskRepo{
				findByIDForUpdFn: func(_ context.Context, _ uuid.UUID) repositories.SingleResult[*entities.Task] {
					return repositories.SingleResult[*entities.Task]{Value: &entities.Task{
						ID: taskID, OwnerID: owner.ID, AssigneeID: &owner.ID, Status: entities.TaskStatusPending,
					}}
				},
				updateFn: func(_ context.Context, _ *entities.Task) error {
					return errors.New("update conflict")
				},
			},
			user: &taskMockUserRepo{
				findByIDFn: func(_ context.Context, id uuid.UUID) repositories.SingleResult[*entities.User] {
					if id == owner.ID {
						return repositories.SingleResult[*entities.User]{Value: owner}
					}
					return repositories.SingleResult[*entities.User]{Value: assignee}
				},
			},
			taskLog: &taskMockTaskLogRepo{},
			tx:      &taskMockTxManager{},
		},
		idemRepo: &taskMockIdemRepo{},
		logger:   taskNewLogger(),
	}

	_, err := uc.AssignTask(context.Background(), appdtos.AssignTaskInput{
		ActorUserID: owner.ID, TaskID: taskID, NewAssigneeID: assignee.ID,
	})
	assert.Error(t, err)
}

func TestAssignTask_TaskLogError(t *testing.T) {
	teamID := uuid.Must(uuid.NewV7())
	owner := &entities.User{ID: uuid.Must(uuid.NewV7()), TeamID: teamID, Name: "Owner", Email: "o@t.com"}
	assignee := &entities.User{ID: uuid.Must(uuid.NewV7()), TeamID: teamID, Name: "Assignee", Email: "a@t.com"}
	taskID := uuid.Must(uuid.NewV7())

	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{
			task: &taskMockTaskRepo{
				findByIDForUpdFn: func(_ context.Context, _ uuid.UUID) repositories.SingleResult[*entities.Task] {
					return repositories.SingleResult[*entities.Task]{Value: &entities.Task{
						ID: taskID, OwnerID: owner.ID, AssigneeID: &owner.ID, Status: entities.TaskStatusPending,
					}}
				},
				updateFn: func(_ context.Context, _ *entities.Task) error { return nil },
			},
			user: &taskMockUserRepo{
				findByIDFn: func(_ context.Context, id uuid.UUID) repositories.SingleResult[*entities.User] {
					if id == owner.ID {
						return repositories.SingleResult[*entities.User]{Value: owner}
					}
					return repositories.SingleResult[*entities.User]{Value: assignee}
				},
			},
			taskLog: &taskMockTaskLogRepo{
				createFn: func(_ context.Context, _ *entities.TaskLog) error {
					return errors.New("log write failed")
				},
			},
			tx: &taskMockTxManager{},
		},
		idemRepo: &taskMockIdemRepo{},
		logger:   taskNewLogger(),
	}

	_, err := uc.AssignTask(context.Background(), appdtos.AssignTaskInput{
		ActorUserID: owner.ID, TaskID: taskID, NewAssigneeID: assignee.ID,
	})
	assert.Error(t, err)
}

func TestListTasks_EmptyResult(t *testing.T) {
	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{
			task: &taskMockTaskRepo{
				findAllFn: func(_ context.Context, _ repositories.TaskFilter) repositories.SliceResult[*entities.Task] {
					return repositories.SliceResult[*entities.Task]{Value: nil, Total: 0}
				},
			},
		},
		idemRepo: &taskMockIdemRepo{},
		logger:   taskNewLogger(),
	}

	out, err := uc.ListTasks(context.Background(), appdtos.ListTasksInput{
		UserID: uuid.Must(uuid.NewV7()), Page: 1, Limit: 10,
	})
	require.NoError(t, err)
	assert.Empty(t, out.Tasks)
	assert.Equal(t, int64(0), out.Total)
}

func TestDeleteTask_RepoDeleteError(t *testing.T) {
	owner := uuid.Must(uuid.NewV7())
	taskID := uuid.Must(uuid.NewV7())

	uc := &taskUsecaseImpl{
		repos: &taskMockRepos{
			task: &taskMockTaskRepo{
				findByIDFn: func(_ context.Context, _ uuid.UUID) repositories.SingleResult[*entities.Task] {
					return repositories.SingleResult[*entities.Task]{Value: &entities.Task{
						ID: taskID, OwnerID: owner,
					}}
				},
				deleteFn: func(_ context.Context, _ uuid.UUID) error {
					return errors.New("delete constraint")
				},
			},
		},
		idemRepo: &taskMockIdemRepo{},
		logger:   taskNewLogger(),
	}

	err := uc.DeleteTask(context.Background(), appdtos.DeleteTaskInput{UserID: owner, TaskID: taskID})
	assert.Error(t, err)
}
