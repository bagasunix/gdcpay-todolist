package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/gofrs/uuid"

	appdtos "gdcpay-todolist/internal/application/dtos"
	"gdcpay-todolist/internal/application/usecases"
	"gdcpay-todolist/internal/domains/entities"
	"gdcpay-todolist/shared/constants"
	apperrors "gdcpay-todolist/shared/errors"
)

type mockTaskUsecase struct {
	createOut appdtos.TaskOutput
	createErr error
	listOut   appdtos.ListTasksOutput
	listErr   error
	getOut    appdtos.TaskOutput
	getErr    error
	updateOut appdtos.TaskOutput
	updateErr error
	deleteErr error
	assignOut appdtos.TaskOutput
	assignErr error
}

func (m *mockTaskUsecase) CreateTask(_ context.Context, _ appdtos.CreateTaskInput) (appdtos.TaskOutput, error) {
	return m.createOut, m.createErr
}
func (m *mockTaskUsecase) ListTasks(_ context.Context, _ appdtos.ListTasksInput) (appdtos.ListTasksOutput, error) {
	return m.listOut, m.listErr
}
func (m *mockTaskUsecase) GetTask(_ context.Context, _ appdtos.GetTaskInput) (appdtos.TaskOutput, error) {
	return m.getOut, m.getErr
}
func (m *mockTaskUsecase) UpdateTask(_ context.Context, _ appdtos.UpdateTaskInput) (appdtos.TaskOutput, error) {
	return m.updateOut, m.updateErr
}
func (m *mockTaskUsecase) DeleteTask(_ context.Context, _ appdtos.DeleteTaskInput) error {
	return m.deleteErr
}
func (m *mockTaskUsecase) AssignTask(_ context.Context, _ appdtos.AssignTaskInput) (appdtos.TaskOutput, error) {
	return m.assignOut, m.assignErr
}

var _ usecases.TaskUsecase = (*mockTaskUsecase)(nil)

type mockAuthUsecase struct {
	registerOut appdtos.RegisterOutput
	registerErr error
	loginOut    appdtos.LoginOutput
	loginErr    error
	logoutErr   error
}

func (m *mockAuthUsecase) Register(_ context.Context, _ appdtos.RegisterInput) (appdtos.RegisterOutput, error) {
	return m.registerOut, m.registerErr
}
func (m *mockAuthUsecase) Login(_ context.Context, _ appdtos.LoginInput) (appdtos.LoginOutput, error) {
	return m.loginOut, m.loginErr
}
func (m *mockAuthUsecase) ValidateToken(_ context.Context, _ string) (*entities.AuthClaims, error) {
	return nil, nil
}
func (m *mockAuthUsecase) Logout(_ context.Context, _ string) error {
	return m.logoutErr
}

var _ usecases.AuthUsecase = (*mockAuthUsecase)(nil)

func sendError(c fiber.Ctx, err error) error {
	if appErr := apperrors.AsAppError(err); appErr != nil {
		return c.Status(appErr.HTTPStatus()).JSON(fiber.Map{"error": appErr.Message})
	}
	return c.Status(500).JSON(fiber.Map{"error": err.Error()})
}

func setupTaskApp(uc *mockTaskUsecase) *fiber.App {
	app := fiber.New()
	h := NewTaskHandler(uc)

	injectUser := func(c fiber.Ctx) error {
		c.Locals(constants.ContextKeyUserID, uuid.Must(uuid.NewV7()))
		return c.Next()
	}

	wrap := func(fn func(fiber.Ctx) error) fiber.Handler {
		return func(c fiber.Ctx) error {
			if err := fn(c); err != nil {
				return sendError(c, err)
			}
			return nil
		}
	}

	app.Post("/tasks", injectUser, wrap(h.Create))
	app.Get("/tasks", injectUser, wrap(h.List))
	app.Get("/tasks/:id", injectUser, wrap(h.Get))
	app.Put("/tasks/:id", injectUser, wrap(h.Update))
	app.Delete("/tasks/:id", injectUser, wrap(h.Delete))
	app.Post("/tasks/:id/assign", injectUser, wrap(h.Assign))

	return app
}

func setupAuthApp(uc *mockAuthUsecase) *fiber.App {
	app := fiber.New()
	h := NewAuthHandler(uc)

	wrap := func(fn func(fiber.Ctx) error) fiber.Handler {
		return func(c fiber.Ctx) error {
			if err := fn(c); err != nil {
				return sendError(c, err)
			}
			return nil
		}
	}

	injectSession := func(c fiber.Ctx) error {
		c.Locals(constants.ContextKeySessionID, "session-123")
		return c.Next()
	}

	app.Post("/auth/register", wrap(h.Register))
	app.Post("/auth/login", wrap(h.Login))
	app.Post("/auth/logout", injectSession, wrap(h.Logout))
	return app
}

func newRequest(method, path string, body any) *http.Request {
	var reader io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		reader = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	return req
}

// --- Task Handler Tests ---

func TestTaskHandler_Create_MissingIdempotencyKey(t *testing.T) {
	app := setupTaskApp(&mockTaskUsecase{})
	resp, _ := app.Test(newRequest("POST", "/tasks", map[string]string{"title": "Test"}))
	if resp.StatusCode != 400 {
		t.Errorf("status = %d, want 400", resp.StatusCode)
	}
}

func TestTaskHandler_Create_InvalidIdempotencyKey(t *testing.T) {
	app := setupTaskApp(&mockTaskUsecase{})
	req := newRequest("POST", "/tasks", map[string]string{"title": "Test"})
	req.Header.Set("Idempotency-Key", "not-a-uuid")
	resp, _ := app.Test(req)
	if resp.StatusCode != 400 {
		t.Errorf("status = %d, want 400", resp.StatusCode)
	}
}

func TestTaskHandler_Create_InvalidBody(t *testing.T) {
	app := setupTaskApp(&mockTaskUsecase{})
	req, _ := http.NewRequest("POST", "/tasks", bytes.NewReader([]byte("not json")))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", uuid.Must(uuid.NewV7()).String())
	resp, _ := app.Test(req)
	if resp.StatusCode != 400 {
		t.Errorf("status = %d, want 400", resp.StatusCode)
	}
}

func TestTaskHandler_Create_MissingTitle(t *testing.T) {
	app := setupTaskApp(&mockTaskUsecase{})
	req := newRequest("POST", "/tasks", map[string]string{"description": "no title"})
	req.Header.Set("Idempotency-Key", uuid.Must(uuid.NewV7()).String())
	resp, _ := app.Test(req)
	if resp.StatusCode != 422 {
		t.Errorf("status = %d, want 422", resp.StatusCode)
	}
}

func TestTaskHandler_Create_Success(t *testing.T) {
	app := setupTaskApp(&mockTaskUsecase{
		createOut: appdtos.TaskOutput{ID: uuid.Must(uuid.NewV7()), Title: "Test", Status: "pending"},
	})
	req := newRequest("POST", "/tasks", map[string]string{"title": "Test"})
	req.Header.Set("Idempotency-Key", uuid.Must(uuid.NewV7()).String())
	resp, _ := app.Test(req)
	if resp.StatusCode != 201 {
		t.Errorf("status = %d, want 201", resp.StatusCode)
	}
}

func TestTaskHandler_Create_UsecaseError(t *testing.T) {
	app := setupTaskApp(&mockTaskUsecase{createErr: apperrors.ErrConflict("dup")})
	req := newRequest("POST", "/tasks", map[string]string{"title": "Test"})
	req.Header.Set("Idempotency-Key", uuid.Must(uuid.NewV7()).String())
	resp, _ := app.Test(req)
	if resp.StatusCode != 409 {
		t.Errorf("status = %d, want 409", resp.StatusCode)
	}
}

func TestTaskHandler_Get_Success(t *testing.T) {
	taskID := uuid.Must(uuid.NewV7())
	app := setupTaskApp(&mockTaskUsecase{
		getOut: appdtos.TaskOutput{ID: taskID, Title: "Found"},
	})
	resp, _ := app.Test(newRequest("GET", "/tasks/"+taskID.String(), nil))
	if resp.StatusCode != 200 {
		t.Errorf("status = %d, want 200", resp.StatusCode)
	}
}

func TestTaskHandler_Get_InvalidID(t *testing.T) {
	app := setupTaskApp(&mockTaskUsecase{})
	resp, _ := app.Test(newRequest("GET", "/tasks/not-a-uuid", nil))
	if resp.StatusCode != 400 {
		t.Errorf("status = %d, want 400", resp.StatusCode)
	}
}

func TestTaskHandler_Get_NotFound(t *testing.T) {
	app := setupTaskApp(&mockTaskUsecase{getErr: apperrors.ErrNotFound("task")})
	resp, _ := app.Test(newRequest("GET", "/tasks/"+uuid.Must(uuid.NewV7()).String(), nil))
	if resp.StatusCode != 404 {
		t.Errorf("status = %d, want 404", resp.StatusCode)
	}
}

func TestTaskHandler_Delete_Success(t *testing.T) {
	app := setupTaskApp(&mockTaskUsecase{})
	resp, _ := app.Test(newRequest("DELETE", "/tasks/"+uuid.Must(uuid.NewV7()).String(), nil))
	if resp.StatusCode != 204 {
		t.Errorf("status = %d, want 204", resp.StatusCode)
	}
}

func TestTaskHandler_Delete_InvalidID(t *testing.T) {
	app := setupTaskApp(&mockTaskUsecase{})
	resp, _ := app.Test(newRequest("DELETE", "/tasks/bad-id", nil))
	if resp.StatusCode != 400 {
		t.Errorf("status = %d, want 400", resp.StatusCode)
	}
}

func TestTaskHandler_List_Success(t *testing.T) {
	app := setupTaskApp(&mockTaskUsecase{
		listOut: appdtos.ListTasksOutput{
			Tasks: []appdtos.TaskOutput{{ID: uuid.Must(uuid.NewV7()), Title: "A"}},
			Total: 1, Page: 1, Limit: 10, TotalPages: 1,
		},
	})
	resp, _ := app.Test(newRequest("GET", "/tasks", nil))
	if resp.StatusCode != 200 {
		t.Errorf("status = %d, want 200", resp.StatusCode)
	}
}

func TestTaskHandler_Update_InvalidBody(t *testing.T) {
	app := setupTaskApp(&mockTaskUsecase{})
	req, _ := http.NewRequest("PUT", "/tasks/"+uuid.Must(uuid.NewV7()).String(), bytes.NewReader([]byte("{bad")))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 400 {
		t.Errorf("status = %d, want 400", resp.StatusCode)
	}
}

func TestTaskHandler_Assign_InvalidBody(t *testing.T) {
	app := setupTaskApp(&mockTaskUsecase{})
	req, _ := http.NewRequest("POST", "/tasks/"+uuid.Must(uuid.NewV7()).String()+"/assign", bytes.NewReader([]byte("bad")))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 400 {
		t.Errorf("status = %d, want 400", resp.StatusCode)
	}
}

func TestTaskHandler_Assign_MissingAssigneeID(t *testing.T) {
	app := setupTaskApp(&mockTaskUsecase{})
	resp, _ := app.Test(newRequest("POST", "/tasks/"+uuid.Must(uuid.NewV7()).String()+"/assign", map[string]string{}))
	if resp.StatusCode != 422 {
		t.Errorf("status = %d, want 422", resp.StatusCode)
	}
}

func TestTaskHandler_Assign_InvalidAssigneeID(t *testing.T) {
	app := setupTaskApp(&mockTaskUsecase{})
	resp, _ := app.Test(newRequest("POST", "/tasks/"+uuid.Must(uuid.NewV7()).String()+"/assign", map[string]string{"assignee_id": "bad"}))
	if resp.StatusCode != 400 {
		t.Errorf("status = %d, want 400", resp.StatusCode)
	}
}

// --- Auth Handler Tests ---

func TestAuthHandler_Register_InvalidBody(t *testing.T) {
	app := setupAuthApp(&mockAuthUsecase{})
	req, _ := http.NewRequest("POST", "/auth/register", bytes.NewReader([]byte("bad")))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 400 {
		t.Errorf("status = %d, want 400", resp.StatusCode)
	}
}

func TestAuthHandler_Register_ValidationFailed(t *testing.T) {
	app := setupAuthApp(&mockAuthUsecase{})
	resp, _ := app.Test(newRequest("POST", "/auth/register", map[string]string{"email": "bad"}))
	if resp.StatusCode != 422 {
		t.Errorf("status = %d, want 422", resp.StatusCode)
	}
}

func TestAuthHandler_Register_Success(t *testing.T) {
	app := setupAuthApp(&mockAuthUsecase{
		registerOut: appdtos.RegisterOutput{ID: uuid.Must(uuid.NewV7()), Name: "Bagas", Email: "b@t.com"},
	})
	resp, _ := app.Test(newRequest("POST", "/auth/register", map[string]string{
		"team_id": uuid.Must(uuid.NewV7()).String(),
		"name":    "Bagas",
		"email":   "bagas@example.com",
		"password": "secret123",
	}))
	if resp.StatusCode != 201 {
		t.Errorf("status = %d, want 201", resp.StatusCode)
	}
}

func TestAuthHandler_Register_UsecaseError(t *testing.T) {
	app := setupAuthApp(&mockAuthUsecase{
		registerErr: apperrors.ErrBadRequest("team not found"),
	})
	resp, _ := app.Test(newRequest("POST", "/auth/register", map[string]string{
		"team_id":  uuid.Must(uuid.NewV7()).String(),
		"name":     "X",
		"email":    "x@example.com",
		"password": "secret123",
	}))
	if resp.StatusCode != 400 {
		t.Errorf("status = %d, want 400", resp.StatusCode)
	}
}

func TestAuthHandler_Login_InvalidBody(t *testing.T) {
	app := setupAuthApp(&mockAuthUsecase{})
	req, _ := http.NewRequest("POST", "/auth/login", bytes.NewReader([]byte("{bad")))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 400 {
		t.Errorf("status = %d, want 400", resp.StatusCode)
	}
}

func TestAuthHandler_Login_ValidationFailed(t *testing.T) {
	app := setupAuthApp(&mockAuthUsecase{})
	resp, _ := app.Test(newRequest("POST", "/auth/login", map[string]string{"email": "not-email"}))
	if resp.StatusCode != 422 {
		t.Errorf("status = %d, want 422", resp.StatusCode)
	}
}

func TestAuthHandler_Login_Success(t *testing.T) {
	app := setupAuthApp(&mockAuthUsecase{
		loginOut: appdtos.LoginOutput{AccessToken: "tok123", TokenType: "Bearer", ExpiresIn: 86400},
	})
	resp, _ := app.Test(newRequest("POST", "/auth/login", map[string]string{
		"email": "user@example.com", "password": "pass",
	}))
	if resp.StatusCode != 200 {
		t.Errorf("status = %d, want 200", resp.StatusCode)
	}
}

func TestAuthHandler_Login_UsecaseError(t *testing.T) {
	app := setupAuthApp(&mockAuthUsecase{
		loginErr: apperrors.ErrUnauthorized("invalid"),
	})
	resp, _ := app.Test(newRequest("POST", "/auth/login", map[string]string{
		"email": "user@example.com", "password": "wrong",
	}))
	if resp.StatusCode != 401 {
		t.Errorf("status = %d, want 401", resp.StatusCode)
	}
}

func TestAuthHandler_Logout_Success(t *testing.T) {
	app := setupAuthApp(&mockAuthUsecase{})
	resp, _ := app.Test(newRequest("POST", "/auth/logout", nil))
	if resp.StatusCode != 204 {
		t.Errorf("status = %d, want 204", resp.StatusCode)
	}
}

func TestAuthHandler_Logout_UsecaseError(t *testing.T) {
	app := setupAuthApp(&mockAuthUsecase{logoutErr: apperrors.ErrCache(nil)})
	resp, _ := app.Test(newRequest("POST", "/auth/logout", nil))
	if resp.StatusCode != 500 {
		t.Errorf("status = %d, want 500", resp.StatusCode)
	}
}
