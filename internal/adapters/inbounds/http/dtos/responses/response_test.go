package responses

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testApp() *fiber.App {
	return fiber.New()
}

func TestGetRequestID_WithLocal(t *testing.T) {
	app := testApp()
	app.Get("/test", func(c fiber.Ctx) error {
		c.Locals("request_id", "req-123")
		id := GetRequestID(c)
		return c.SendString(id)
	})

	req, _ := http.NewRequest("GET", "/test", nil)
	resp, _ := app.Test(req)
	body := make([]byte, 1024)
	n, _ := resp.Body.Read(body)
	assert.Equal(t, "req-123", string(body[:n]))
}

func TestGetRequestID_WithoutLocal(t *testing.T) {
	app := testApp()
	app.Get("/test", func(c fiber.Ctx) error {
		id := GetRequestID(c)
		return c.SendString(id)
	})

	req, _ := http.NewRequest("GET", "/test", nil)
	resp, _ := app.Test(req)
	body := make([]byte, 1024)
	n, _ := resp.Body.Read(body)
	assert.Equal(t, "", string(body[:n]))
}

func TestOK_Returns200WithData(t *testing.T) {
	app := testApp()
	type sample struct {
		Name string `json:"name"`
	}

	app.Get("/test", func(c fiber.Ctx) error {
		c.Locals("request_id", "abc-123")
		return OK(c, sample{Name: "test"})
	})

	req, _ := http.NewRequest("GET", "/test", nil)
	resp, _ := app.Test(req)

	assert.Equal(t, 200, resp.StatusCode)

	var body Response[sample]
	err := json.NewDecoder(resp.Body).Decode(&body)
	require.NoError(t, err)
	assert.Equal(t, "test", body.Data.Name)
	assert.Equal(t, "abc-123", body.RequestID)
}

func TestCreated_Returns201WithData(t *testing.T) {
	app := testApp()
	type item struct {
		ID string `json:"id"`
	}

	app.Post("/test", func(c fiber.Ctx) error {
		c.Locals("request_id", "req-456")
		return Created(c, item{ID: "new-id"})
	})

	req, _ := http.NewRequest("POST", "/test", nil)
	resp, _ := app.Test(req)

	assert.Equal(t, 201, resp.StatusCode)

	var body Response[item]
	err := json.NewDecoder(resp.Body).Decode(&body)
	require.NoError(t, err)
	assert.Equal(t, "new-id", body.Data.ID)
	assert.Equal(t, "req-456", body.RequestID)
}

func TestOKPaginated_ReturnsPaginatedData(t *testing.T) {
	app := testApp()

	app.Get("/test", func(c fiber.Ctx) error {
		c.Locals("request_id", "req-789")
		data := []string{"a", "b", "c"}
		meta := PaginationMeta{
			Page:       1,
			PageSize:   10,
			Total:      3,
			TotalPages: 1,
			HasNext:    false,
			HasPrev:    false,
		}
		return OKPaginated(c, data, meta)
	})

	req, _ := http.NewRequest("GET", "/test", nil)
	resp, _ := app.Test(req)

	assert.Equal(t, 200, resp.StatusCode)

	var body PaginatedResponse[string]
	err := json.NewDecoder(resp.Body).Decode(&body)
	require.NoError(t, err)
	assert.Len(t, body.Data, 3)
	assert.Equal(t, "a", body.Data[0])
	assert.Equal(t, 1, body.Meta.Page)
	assert.Equal(t, int64(3), body.Meta.Total)
	assert.Equal(t, "req-789", body.RequestID)
}

func TestOKPaginated_EmptySlice(t *testing.T) {
	app := testApp()

	app.Get("/test", func(c fiber.Ctx) error {
		meta := PaginationMeta{Page: 1, PageSize: 10, Total: 0, TotalPages: 0}
		return OKPaginated(c, []string{}, meta)
	})

	req, _ := http.NewRequest("GET", "/test", nil)
	resp, _ := app.Test(req)

	assert.Equal(t, 200, resp.StatusCode)

	var body PaginatedResponse[string]
	err := json.NewDecoder(resp.Body).Decode(&body)
	require.NoError(t, err)
	assert.Empty(t, body.Data)
}

func TestAuthResponseStructs(t *testing.T) {
	t.Run("RegisterResponse fields", func(t *testing.T) {
		r := RegisterResponse{ID: "u-1", TeamID: "t-1", Name: "Alice", Email: "alice@test.com"}
		assert.Equal(t, "u-1", r.ID)
		assert.Equal(t, "t-1", r.TeamID)
		assert.Equal(t, "Alice", r.Name)
		assert.Equal(t, "alice@test.com", r.Email)
	})

	t.Run("LoginResponse fields", func(t *testing.T) {
		r := LoginResponse{AccessToken: "tok", TokenType: "Bearer", ExpiresIn: 3600}
		assert.Equal(t, "tok", r.AccessToken)
		assert.Equal(t, "Bearer", r.TokenType)
		assert.Equal(t, int64(3600), r.ExpiresIn)
	})

	t.Run("TaskResponse fields", func(t *testing.T) {
		assignee := "assignee-id"
		now := time.Now()
		r := TaskResponse{
			ID: "t-1", OwnerID: "o-1", AssigneeID: &assignee,
			Title: "Do work", Description: "desc", Status: "pending",
			CreatedAt: now, UpdatedAt: now,
		}
		assert.Equal(t, "t-1", r.ID)
		assert.Equal(t, "o-1", r.OwnerID)
		assert.NotNil(t, r.AssigneeID)
		assert.Equal(t, "assignee-id", *r.AssigneeID)
		assert.Equal(t, "Do work", r.Title)
	})

	t.Run("TaskResponse nil assignee", func(t *testing.T) {
		r := TaskResponse{ID: "t-2", AssigneeID: nil}
		assert.Nil(t, r.AssigneeID)
	})
}
