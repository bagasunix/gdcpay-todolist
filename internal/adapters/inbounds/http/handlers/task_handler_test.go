package handlers

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/gofrs/uuid"
	"github.com/stretchr/testify/assert"

	appdtos "gdcpay-todolist/internal/application/dtos"
	"gdcpay-todolist/internal/application/usecases"
	"gdcpay-todolist/shared/constants"
	apperrors "gdcpay-todolist/shared/errors"
)

type mockTaskUsecase struct {
	createFn func(ctx context.Context, input appdtos.CreateTaskInput) (appdtos.TaskOutput, error)
	listFn   func(ctx context.Context, input appdtos.ListTasksInput) (appdtos.ListTasksOutput, error)
	getFn    func(ctx context.Context, input appdtos.GetTaskInput) (appdtos.TaskOutput, error)
	updateFn func(ctx context.Context, input appdtos.UpdateTaskInput) (appdtos.TaskOutput, error)
	deleteFn func(ctx context.Context, input appdtos.DeleteTaskInput) error
	assignFn func(ctx context.Context, input appdtos.AssignTaskInput) (appdtos.TaskOutput, error)
}

func (m *mockTaskUsecase) CreateTask(ctx context.Context, input appdtos.CreateTaskInput) (appdtos.TaskOutput, error) {
	if m.createFn != nil {
		return m.createFn(ctx, input)
	}
	return appdtos.TaskOutput{}, nil
}
func (m *mockTaskUsecase) ListTasks(ctx context.Context, input appdtos.ListTasksInput) (appdtos.ListTasksOutput, error) {
	if m.listFn != nil {
		return m.listFn(ctx, input)
	}
	return appdtos.ListTasksOutput{}, nil
}
func (m *mockTaskUsecase) GetTask(ctx context.Context, input appdtos.GetTaskInput) (appdtos.TaskOutput, error) {
	if m.getFn != nil {
		return m.getFn(ctx, input)
	}
	return appdtos.TaskOutput{}, nil
}
func (m *mockTaskUsecase) UpdateTask(ctx context.Context, input appdtos.UpdateTaskInput) (appdtos.TaskOutput, error) {
	if m.updateFn != nil {
		return m.updateFn(ctx, input)
	}
	return appdtos.TaskOutput{}, nil
}
func (m *mockTaskUsecase) DeleteTask(ctx context.Context, input appdtos.DeleteTaskInput) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, input)
	}
	return nil
}
func (m *mockTaskUsecase) AssignTask(ctx context.Context, input appdtos.AssignTaskInput) (appdtos.TaskOutput, error) {
	if m.assignFn != nil {
		return m.assignFn(ctx, input)
	}
	return appdtos.TaskOutput{}, nil
}

var _ usecases.TaskUsecase = (*mockTaskUsecase)(nil)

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


func TestTaskHandler_Create_MissingIdempotencyKey(t *testing.T) {
	app := setupTaskApp(&mockTaskUsecase{})

	resp, _ := app.Test(newRequest("POST", "/tasks", map[string]string{"title": "Test"}))
	assert.Equal(t, 400, resp.StatusCode)
}

func TestTaskHandler_Create_InvalidIdempotencyKey(t *testing.T) {
	app := setupTaskApp(&mockTaskUsecase{})
	req := newRequest("POST", "/tasks", map[string]string{"title": "Test"})
	req.Header.Set("Idempotency-Key", "not-a-uuid")

	resp, _ := app.Test(req)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestTaskHandler_Create_InvalidBody(t *testing.T) {
	app := setupTaskApp(&mockTaskUsecase{})
	req, _ := http.NewRequest("POST", "/tasks", bytes.NewReader([]byte("not json")))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", uuid.Must(uuid.NewV7()).String())

	resp, _ := app.Test(req)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestTaskHandler_Create_MissingTitle(t *testing.T) {
	app := setupTaskApp(&mockTaskUsecase{})
	req := newRequest("POST", "/tasks", map[string]string{"description": "no title"})
	req.Header.Set("Idempotency-Key", uuid.Must(uuid.NewV7()).String())

	resp, _ := app.Test(req)
	assert.Equal(t, 422, resp.StatusCode)
}

func TestTaskHandler_Create_Success(t *testing.T) {
	app := setupTaskApp(&mockTaskUsecase{
		createFn: func(_ context.Context, _ appdtos.CreateTaskInput) (appdtos.TaskOutput, error) {
			return appdtos.TaskOutput{ID: uuid.Must(uuid.NewV7()), Title: "Test", Status: "pending"}, nil
		},
	})
	req := newRequest("POST", "/tasks", map[string]string{"title": "Test"})
	req.Header.Set("Idempotency-Key", uuid.Must(uuid.NewV7()).String())

	resp, _ := app.Test(req)
	assert.Equal(t, 201, resp.StatusCode)
}

func TestTaskHandler_Create_UsecaseError(t *testing.T) {
	app := setupTaskApp(&mockTaskUsecase{
		createFn: func(_ context.Context, _ appdtos.CreateTaskInput) (appdtos.TaskOutput, error) {
			return appdtos.TaskOutput{}, apperrors.ErrConflict("dup")
		},
	})
	req := newRequest("POST", "/tasks", map[string]string{"title": "Test"})
	req.Header.Set("Idempotency-Key", uuid.Must(uuid.NewV7()).String())

	resp, _ := app.Test(req)
	assert.Equal(t, 409, resp.StatusCode)
}


func TestTaskHandler_Get_Success(t *testing.T) {
	taskID := uuid.Must(uuid.NewV7())
	app := setupTaskApp(&mockTaskUsecase{
		getFn: func(_ context.Context, _ appdtos.GetTaskInput) (appdtos.TaskOutput, error) {
			return appdtos.TaskOutput{ID: taskID, Title: "Found"}, nil
		},
	})

	resp, _ := app.Test(newRequest("GET", "/tasks/"+taskID.String(), nil))
	assert.Equal(t, 200, resp.StatusCode)
}

func TestTaskHandler_Get_InvalidID(t *testing.T) {
	app := setupTaskApp(&mockTaskUsecase{})

	resp, _ := app.Test(newRequest("GET", "/tasks/not-a-uuid", nil))
	assert.Equal(t, 400, resp.StatusCode)
}

func TestTaskHandler_Get_NotFound(t *testing.T) {
	app := setupTaskApp(&mockTaskUsecase{
		getFn: func(_ context.Context, _ appdtos.GetTaskInput) (appdtos.TaskOutput, error) {
			return appdtos.TaskOutput{}, apperrors.ErrNotFound("task")
		},
	})

	resp, _ := app.Test(newRequest("GET", "/tasks/"+uuid.Must(uuid.NewV7()).String(), nil))
	assert.Equal(t, 404, resp.StatusCode)
}


func TestTaskHandler_List_Success(t *testing.T) {
	app := setupTaskApp(&mockTaskUsecase{
		listFn: func(_ context.Context, _ appdtos.ListTasksInput) (appdtos.ListTasksOutput, error) {
			return appdtos.ListTasksOutput{
				Tasks: []appdtos.TaskOutput{{ID: uuid.Must(uuid.NewV7()), Title: "A"}},
				Total: 1, Page: 1, Limit: 10, TotalPages: 1,
			}, nil
		},
	})

	resp, _ := app.Test(newRequest("GET", "/tasks", nil))
	assert.Equal(t, 200, resp.StatusCode)
}


func TestTaskHandler_Update_InvalidBody(t *testing.T) {
	app := setupTaskApp(&mockTaskUsecase{})
	req, _ := http.NewRequest("PUT", "/tasks/"+uuid.Must(uuid.NewV7()).String(), bytes.NewReader([]byte("{bad")))
	req.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(req)
	assert.Equal(t, 400, resp.StatusCode)
}


func TestTaskHandler_Delete_Success(t *testing.T) {
	app := setupTaskApp(&mockTaskUsecase{})

	resp, _ := app.Test(newRequest("DELETE", "/tasks/"+uuid.Must(uuid.NewV7()).String(), nil))
	assert.Equal(t, 204, resp.StatusCode)
}

func TestTaskHandler_Delete_InvalidID(t *testing.T) {
	app := setupTaskApp(&mockTaskUsecase{})

	resp, _ := app.Test(newRequest("DELETE", "/tasks/bad-id", nil))
	assert.Equal(t, 400, resp.StatusCode)
}


func TestTaskHandler_Assign_InvalidBody(t *testing.T) {
	app := setupTaskApp(&mockTaskUsecase{})
	req, _ := http.NewRequest("POST", "/tasks/"+uuid.Must(uuid.NewV7()).String()+"/assign", bytes.NewReader([]byte("bad")))
	req.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(req)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestTaskHandler_Assign_MissingAssigneeID(t *testing.T) {
	app := setupTaskApp(&mockTaskUsecase{})

	resp, _ := app.Test(newRequest("POST", "/tasks/"+uuid.Must(uuid.NewV7()).String()+"/assign", map[string]string{}))
	assert.Equal(t, 422, resp.StatusCode)
}

func TestTaskHandler_Assign_InvalidAssigneeID(t *testing.T) {
	app := setupTaskApp(&mockTaskUsecase{})

	resp, _ := app.Test(newRequest("POST", "/tasks/"+uuid.Must(uuid.NewV7()).String()+"/assign", map[string]string{"assignee_id": "bad"}))
	assert.Equal(t, 400, resp.StatusCode)
}

func TestTaskHandler_Assign_Success(t *testing.T) {
	taskID := uuid.Must(uuid.NewV7())
	assigneeID := uuid.Must(uuid.NewV7())

	app := setupTaskApp(&mockTaskUsecase{
		assignFn: func(_ context.Context, _ appdtos.AssignTaskInput) (appdtos.TaskOutput, error) {
			return appdtos.TaskOutput{
				ID: taskID, Title: "Reassigned", Status: "pending", AssigneeID: &assigneeID,
			}, nil
		},
	})

	req := newRequest("POST", "/tasks/"+taskID.String()+"/assign", map[string]string{"assignee_id": assigneeID.String()})
	resp, _ := app.Test(req)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestTaskHandler_Assign_InvalidTaskID(t *testing.T) {
	app := setupTaskApp(&mockTaskUsecase{})
	assigneeID := uuid.Must(uuid.NewV7())

	req := newRequest("POST", "/tasks/bad-id/assign", map[string]string{"assignee_id": assigneeID.String()})
	resp, _ := app.Test(req)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestTaskHandler_Assign_UsecaseError(t *testing.T) {
	taskID := uuid.Must(uuid.NewV7())
	assigneeID := uuid.Must(uuid.NewV7())

	app := setupTaskApp(&mockTaskUsecase{
		assignFn: func(_ context.Context, _ appdtos.AssignTaskInput) (appdtos.TaskOutput, error) {
			return appdtos.TaskOutput{}, apperrors.ErrForbidden("not allowed")
		},
	})

	req := newRequest("POST", "/tasks/"+taskID.String()+"/assign", map[string]string{"assignee_id": assigneeID.String()})
	resp, _ := app.Test(req)
	assert.Equal(t, 403, resp.StatusCode)
}

func TestTaskHandler_Update_Success(t *testing.T) {
	taskID := uuid.Must(uuid.NewV7())

	app := setupTaskApp(&mockTaskUsecase{
		updateFn: func(_ context.Context, _ appdtos.UpdateTaskInput) (appdtos.TaskOutput, error) {
			return appdtos.TaskOutput{
				ID: taskID, Title: "Updated", Description: "New desc", Status: "done",
			}, nil
		},
	})

	req := newRequest("PUT", "/tasks/"+taskID.String(), map[string]string{
		"title": "Updated", "description": "New desc", "status": "done",
	})
	resp, _ := app.Test(req)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestTaskHandler_Update_InvalidTaskID(t *testing.T) {
	app := setupTaskApp(&mockTaskUsecase{})

	req := newRequest("PUT", "/tasks/bad-id", map[string]string{
		"title": "Updated", "status": "done",
	})
	resp, _ := app.Test(req)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestTaskHandler_Update_MissingTitle(t *testing.T) {
	taskID := uuid.Must(uuid.NewV7())
	app := setupTaskApp(&mockTaskUsecase{})

	req := newRequest("PUT", "/tasks/"+taskID.String(), map[string]string{
		"description": "no title", "status": "done",
	})
	resp, _ := app.Test(req)
	assert.Equal(t, 422, resp.StatusCode)
}

func TestTaskHandler_Update_InvalidStatus(t *testing.T) {
	taskID := uuid.Must(uuid.NewV7())
	app := setupTaskApp(&mockTaskUsecase{})

	req := newRequest("PUT", "/tasks/"+taskID.String(), map[string]string{
		"title": "X", "status": "invalid_status",
	})
	resp, _ := app.Test(req)
	assert.Equal(t, 422, resp.StatusCode)
}

func TestTaskHandler_Update_UsecaseError(t *testing.T) {
	taskID := uuid.Must(uuid.NewV7())
	app := setupTaskApp(&mockTaskUsecase{
		updateFn: func(_ context.Context, _ appdtos.UpdateTaskInput) (appdtos.TaskOutput, error) {
			return appdtos.TaskOutput{}, apperrors.ErrForbidden("no access")
		},
	})

	req := newRequest("PUT", "/tasks/"+taskID.String(), map[string]string{
		"title": "X", "status": "done",
	})
	resp, _ := app.Test(req)
	assert.Equal(t, 403, resp.StatusCode)
}

func TestTaskHandler_List_WithQueryParams(t *testing.T) {
	app := setupTaskApp(&mockTaskUsecase{
		listFn: func(_ context.Context, input appdtos.ListTasksInput) (appdtos.ListTasksOutput, error) {
			assert.Equal(t, "done", input.Status)
			assert.Equal(t, "keyword", input.Search)
			assert.Equal(t, 2, input.Page)
			assert.Equal(t, 5, input.Limit)
			return appdtos.ListTasksOutput{
				Tasks:      []appdtos.TaskOutput{{ID: uuid.Must(uuid.NewV7()), Title: "Filtered"}},
				Total:      1, Page: 2, Limit: 5, TotalPages: 1, HasNext: false, HasPrev: true,
			}, nil
		},
	})

	resp, _ := app.Test(newRequest("GET", "/tasks?status=done&search=keyword&page=2&limit=5", nil))
	assert.Equal(t, 200, resp.StatusCode)
}

func TestTaskHandler_List_UsecaseError(t *testing.T) {
	app := setupTaskApp(&mockTaskUsecase{
		listFn: func(_ context.Context, _ appdtos.ListTasksInput) (appdtos.ListTasksOutput, error) {
			return appdtos.ListTasksOutput{}, apperrors.ErrInternal(errors.New("db failure"))
		},
	})

	resp, _ := app.Test(newRequest("GET", "/tasks", nil))
	assert.Equal(t, 500, resp.StatusCode)
}

func TestTaskHandler_Delete_UsecaseError(t *testing.T) {
	taskID := uuid.Must(uuid.NewV7())
	app := setupTaskApp(&mockTaskUsecase{
		deleteFn: func(_ context.Context, _ appdtos.DeleteTaskInput) error {
			return apperrors.ErrForbidden("only owner")
		},
	})

	resp, _ := app.Test(newRequest("DELETE", "/tasks/"+taskID.String(), nil))
	assert.Equal(t, 403, resp.StatusCode)
}
