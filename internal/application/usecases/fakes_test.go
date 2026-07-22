package usecases

import (
	"context"
	"io"
	"log/slog"
	"time"

	"github.com/gofrs/uuid"
	"github.com/phuslu/log"

	"gdcpay-todolist/internal/adapters/outbounds/persistence/postgresql"
	"gdcpay-todolist/internal/domains/entities"
	"gdcpay-todolist/internal/domains/repositories"
	apperrors "gdcpay-todolist/shared/errors"
)

type mockRepos struct {
	user    repositories.UserRepository
	team    repositories.TeamRepository
	task    repositories.TaskRepository
	taskLog repositories.TaskLogRepository
	tx      repositories.TxManager
}

func (m *mockRepos) GetUser() repositories.UserRepository       { return m.user }
func (m *mockRepos) GetTeam() repositories.TeamRepository       { return m.team }
func (m *mockRepos) GetTask() repositories.TaskRepository       { return m.task }
func (m *mockRepos) GetTaskLog() repositories.TaskLogRepository { return m.taskLog }
func (m *mockRepos) GetTxManager() repositories.TxManager       { return m.tx }

var _ postgresql.Repositories = (*mockRepos)(nil)

type mockTaskRepo struct {
	tasks map[uuid.UUID]*entities.Task
}

func newMockTaskRepo() *mockTaskRepo {
	return &mockTaskRepo{tasks: make(map[uuid.UUID]*entities.Task)}
}

func (r *mockTaskRepo) Create(_ context.Context, task *entities.Task) error {
	r.tasks[task.ID] = task
	return nil
}

func (r *mockTaskRepo) FindByID(_ context.Context, id uuid.UUID) repositories.SingleResult[*entities.Task] {
	t, ok := r.tasks[id]
	if !ok {
		return repositories.SingleResult[*entities.Task]{Error: apperrors.ErrNotFound("task")}
	}
	return repositories.SingleResult[*entities.Task]{Value: t}
}

func (r *mockTaskRepo) FindByIDForUpdate(_ context.Context, id uuid.UUID) repositories.SingleResult[*entities.Task] {
	return r.FindByID(context.TODO(), id)
}

func (r *mockTaskRepo) FindAll(_ context.Context, filter repositories.TaskFilter) repositories.SliceResult[*entities.Task] {
	var result []*entities.Task
	for _, t := range r.tasks {
		if filter.UserID != uuid.Nil && t.OwnerID != filter.UserID && (t.AssigneeID == nil || *t.AssigneeID != filter.UserID) {
			continue
		}
		if filter.Status != "" && string(t.Status) != filter.Status {
			continue
		}
		result = append(result, t)
	}
	return repositories.NewSliceResult(result, int64(len(result)), 1, filter.Limit)
}

func (r *mockTaskRepo) Update(_ context.Context, task *entities.Task) error {
	r.tasks[task.ID] = task
	return nil
}

func (r *mockTaskRepo) Delete(_ context.Context, id uuid.UUID) error {
	delete(r.tasks, id)
	return nil
}

type mockUserRepo struct {
	users   map[uuid.UUID]*entities.User
	byEmail map[string]*entities.User
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{
		users:   make(map[uuid.UUID]*entities.User),
		byEmail: make(map[string]*entities.User),
	}
}

func (r *mockUserRepo) Create(_ context.Context, user *entities.User) error {
	r.users[user.ID] = user
	r.byEmail[user.Email] = user
	return nil
}

func (r *mockUserRepo) FindByEmail(_ context.Context, email string) repositories.SingleResult[*entities.User] {
	u, ok := r.byEmail[email]
	if !ok {
		return repositories.SingleResult[*entities.User]{Error: apperrors.ErrNotFound("user")}
	}
	return repositories.SingleResult[*entities.User]{Value: u}
}

func (r *mockUserRepo) FindByID(_ context.Context, id uuid.UUID) repositories.SingleResult[*entities.User] {
	u, ok := r.users[id]
	if !ok {
		return repositories.SingleResult[*entities.User]{Error: apperrors.ErrNotFound("user")}
	}
	return repositories.SingleResult[*entities.User]{Value: u}
}

type mockTeamRepo struct {
	teams map[uuid.UUID]*entities.Team
}

func newMockTeamRepo() *mockTeamRepo {
	return &mockTeamRepo{teams: make(map[uuid.UUID]*entities.Team)}
}

func (r *mockTeamRepo) FindByID(_ context.Context, id uuid.UUID) repositories.SingleResult[*entities.Team] {
	t, ok := r.teams[id]
	if !ok {
		return repositories.SingleResult[*entities.Team]{Error: apperrors.ErrNotFound("team")}
	}
	return repositories.SingleResult[*entities.Team]{Value: t}
}

type mockTaskLogRepo struct {
	logs []*entities.TaskLog
}

func (r *mockTaskLogRepo) Create(_ context.Context, log *entities.TaskLog) error {
	r.logs = append(r.logs, log)
	return nil
}

type mockTxManager struct{}

func (m *mockTxManager) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

type mockIdemRepo struct {
	locks   map[string]bool
	entries map[string]idemEntry
	lockErr error
}

type idemEntry struct {
	body       []byte
	statusCode int
}

func newMockIdemRepo() *mockIdemRepo {
	return &mockIdemRepo{
		locks:   make(map[string]bool),
		entries: make(map[string]idemEntry),
	}
}

func (r *mockIdemRepo) TryLock(_ context.Context, key string, _ time.Duration) (bool, error) {
	if r.lockErr != nil {
		return false, r.lockErr
	}
	if r.locks[key] {
		return false, nil
	}
	r.locks[key] = true
	return true, nil
}

func (r *mockIdemRepo) Unlock(_ context.Context, key string) error {
	delete(r.locks, key)
	return nil
}

func (r *mockIdemRepo) Lookup(_ context.Context, key string) ([]byte, int, bool, error) {
	e, ok := r.entries[key]
	if !ok {
		return nil, 0, false, nil
	}
	return e.body, e.statusCode, true, nil
}

func (r *mockIdemRepo) Cache(_ context.Context, key string, statusCode int, body []byte, _ time.Duration) error {
	r.entries[key] = idemEntry{body: body, statusCode: statusCode}
	return nil
}

type mockSessionRepo struct {
	sessions map[string]string
}

func newMockSessionRepo() *mockSessionRepo {
	return &mockSessionRepo{sessions: make(map[string]string)}
}

func (r *mockSessionRepo) Save(_ context.Context, sessionID, userID string, _ time.Duration) error {
	r.sessions[sessionID] = userID
	return nil
}

func (r *mockSessionRepo) Exists(_ context.Context, sessionID string) (bool, error) {
	_, ok := r.sessions[sessionID]
	return ok, nil
}

func (r *mockSessionRepo) Delete(_ context.Context, sessionID string) error {
	delete(r.sessions, sessionID)
	return nil
}

var _ repositories.SessionRepository = (*mockSessionRepo)(nil)

type errorUserRepo struct {
	*mockUserRepo
	createFn func(ctx context.Context, user *entities.User) error
	findFn   func(ctx context.Context, email string) repositories.SingleResult[*entities.User]
}

func (r *errorUserRepo) Create(ctx context.Context, user *entities.User) error {
	if r.createFn != nil {
		return r.createFn(ctx, user)
	}
	return r.mockUserRepo.Create(ctx, user)
}

func (r *errorUserRepo) FindByEmail(ctx context.Context, email string) repositories.SingleResult[*entities.User] {
	if r.findFn != nil {
		return r.findFn(ctx, email)
	}
	return r.mockUserRepo.FindByEmail(ctx, email)
}

type errorTaskRepo struct {
	*mockTaskRepo
	findAllFn func(ctx context.Context, filter repositories.TaskFilter) repositories.SliceResult[*entities.Task]
}

func (r *errorTaskRepo) FindAll(ctx context.Context, filter repositories.TaskFilter) repositories.SliceResult[*entities.Task] {
	if r.findAllFn != nil {
		return r.findAllFn(ctx, filter)
	}
	return r.mockTaskRepo.FindAll(ctx, filter)
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func newLogger() *log.Logger {
	return &log.Logger{}
}

func setupTaskUsecase() (*taskUsecaseImpl, *mockTaskRepo, *mockUserRepo, *mockIdemRepo) {
	taskRepo := newMockTaskRepo()
	userRepo := newMockUserRepo()
	taskLogRepo := &mockTaskLogRepo{}
	idemRepo := newMockIdemRepo()

	repos := &mockRepos{
		task: taskRepo, user: userRepo, taskLog: taskLogRepo, tx: &mockTxManager{},
	}

	uc := &taskUsecaseImpl{repos: repos, idemRepo: idemRepo, logger: newLogger()}
	return uc, taskRepo, userRepo, idemRepo
}
