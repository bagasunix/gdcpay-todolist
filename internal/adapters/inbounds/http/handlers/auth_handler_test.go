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
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	appdtos "gdcpay-todolist/internal/application/dtos"
	"gdcpay-todolist/internal/application/usecases"
	"gdcpay-todolist/internal/domains/entities"
	"gdcpay-todolist/shared/constants"
	apperrors "gdcpay-todolist/shared/errors"
)

type mockAuthUsecase struct {
	registerFn  func(ctx context.Context, input appdtos.RegisterInput) (appdtos.RegisterOutput, error)
	loginFn     func(ctx context.Context, input appdtos.LoginInput) (appdtos.LoginOutput, error)
	validateFn  func(ctx context.Context, token string) (*entities.AuthClaims, error)
	logoutFn    func(ctx context.Context, sessionID string) error
}

func (m *mockAuthUsecase) Register(ctx context.Context, input appdtos.RegisterInput) (appdtos.RegisterOutput, error) {
	if m.registerFn != nil {
		return m.registerFn(ctx, input)
	}
	return appdtos.RegisterOutput{}, nil
}
func (m *mockAuthUsecase) Login(ctx context.Context, input appdtos.LoginInput) (appdtos.LoginOutput, error) {
	if m.loginFn != nil {
		return m.loginFn(ctx, input)
	}
	return appdtos.LoginOutput{}, nil
}
func (m *mockAuthUsecase) ValidateToken(ctx context.Context, token string) (*entities.AuthClaims, error) {
	if m.validateFn != nil {
		return m.validateFn(ctx, token)
	}
	return nil, nil
}
func (m *mockAuthUsecase) Logout(ctx context.Context, sessionID string) error {
	if m.logoutFn != nil {
		return m.logoutFn(ctx, sessionID)
	}
	return nil
}

var _ usecases.AuthUsecase = (*mockAuthUsecase)(nil)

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

func sendError(c fiber.Ctx, err error) error {
	if appErr := apperrors.AsAppError(err); appErr != nil {
		return c.Status(appErr.HTTPStatus()).JSON(fiber.Map{"error": appErr.Message})
	}
	return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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


func TestAuthHandler_Register_InvalidBody(t *testing.T) {
	app := setupAuthApp(&mockAuthUsecase{})
	req, _ := http.NewRequest("POST", "/auth/register", bytes.NewReader([]byte("bad")))
	req.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(req)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestAuthHandler_Register_ValidationFailed(t *testing.T) {
	app := setupAuthApp(&mockAuthUsecase{})

	resp, _ := app.Test(newRequest("POST", "/auth/register", map[string]string{"email": "bad"}))
	assert.Equal(t, 422, resp.StatusCode)
}

func TestAuthHandler_Register_Success(t *testing.T) {
	app := setupAuthApp(&mockAuthUsecase{
		registerFn: func(_ context.Context, _ appdtos.RegisterInput) (appdtos.RegisterOutput, error) {
			return appdtos.RegisterOutput{ID: uuid.Must(uuid.NewV7()), Name: "Bagas", Email: "b@t.com"}, nil
		},
	})

	resp, _ := app.Test(newRequest("POST", "/auth/register", map[string]string{
		"team_id": uuid.Must(uuid.NewV7()).String(),
		"name":    "Bagas",
		"email":   "bagas@example.com",
		"password": "secret123",
	}))
	assert.Equal(t, 201, resp.StatusCode)
}

func TestAuthHandler_Register_UsecaseError(t *testing.T) {
	app := setupAuthApp(&mockAuthUsecase{
		registerFn: func(_ context.Context, _ appdtos.RegisterInput) (appdtos.RegisterOutput, error) {
			return appdtos.RegisterOutput{}, apperrors.ErrBadRequest("team not found")
		},
	})

	resp, _ := app.Test(newRequest("POST", "/auth/register", map[string]string{
		"team_id":  uuid.Must(uuid.NewV7()).String(),
		"name":     "X",
		"email":    "x@example.com",
		"password": "secret123",
	}))
	assert.Equal(t, 400, resp.StatusCode)
}


func TestAuthHandler_Login_InvalidBody(t *testing.T) {
	app := setupAuthApp(&mockAuthUsecase{})
	req, _ := http.NewRequest("POST", "/auth/login", bytes.NewReader([]byte("{bad")))
	req.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(req)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestAuthHandler_Login_ValidationFailed(t *testing.T) {
	app := setupAuthApp(&mockAuthUsecase{})

	resp, _ := app.Test(newRequest("POST", "/auth/login", map[string]string{"email": "not-email"}))
	assert.Equal(t, 422, resp.StatusCode)
}

func TestAuthHandler_Login_Success(t *testing.T) {
	app := setupAuthApp(&mockAuthUsecase{
		loginFn: func(_ context.Context, _ appdtos.LoginInput) (appdtos.LoginOutput, error) {
			return appdtos.LoginOutput{AccessToken: "tok123", TokenType: "Bearer", ExpiresIn: 86400}, nil
		},
	})

	resp, _ := app.Test(newRequest("POST", "/auth/login", map[string]string{
		"email": "user@example.com", "password": "pass",
	}))
	assert.Equal(t, 200, resp.StatusCode)
}

func TestAuthHandler_Login_UsecaseError(t *testing.T) {
	app := setupAuthApp(&mockAuthUsecase{
		loginFn: func(_ context.Context, _ appdtos.LoginInput) (appdtos.LoginOutput, error) {
			return appdtos.LoginOutput{}, apperrors.ErrUnauthorized("invalid")
		},
	})

	resp, _ := app.Test(newRequest("POST", "/auth/login", map[string]string{
		"email": "user@example.com", "password": "wrong",
	}))
	require.Equal(t, 401, resp.StatusCode)
}


func TestAuthHandler_Logout_Success(t *testing.T) {
	app := setupAuthApp(&mockAuthUsecase{})

	resp, _ := app.Test(newRequest("POST", "/auth/logout", nil))
	assert.Equal(t, 204, resp.StatusCode)
}

func TestAuthHandler_Logout_UsecaseError(t *testing.T) {
	app := setupAuthApp(&mockAuthUsecase{
		logoutFn: func(_ context.Context, _ string) error {
			return apperrors.ErrCache(nil)
		},
	})

	resp, _ := app.Test(newRequest("POST", "/auth/logout", nil))
	assert.Equal(t, 500, resp.StatusCode)
}
