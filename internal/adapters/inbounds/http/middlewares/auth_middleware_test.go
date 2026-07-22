package middlewares

import (
	"context"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/gofrs/uuid"
	"github.com/stretchr/testify/assert"

	appdtos "gdcpay-todolist/internal/application/dtos"
	"gdcpay-todolist/internal/application/usecases"
	"gdcpay-todolist/internal/domains/entities"
	"gdcpay-todolist/shared/constants"
	apperrors "gdcpay-todolist/shared/errors"
)

type mockAuthUC struct {
	validateFn func(ctx context.Context, token string) (*entities.AuthClaims, error)
}

func (m *mockAuthUC) Register(_ context.Context, _ appdtos.RegisterInput) (appdtos.RegisterOutput, error) {
	return appdtos.RegisterOutput{}, nil
}
func (m *mockAuthUC) Login(_ context.Context, _ appdtos.LoginInput) (appdtos.LoginOutput, error) {
	return appdtos.LoginOutput{}, nil
}
func (m *mockAuthUC) ValidateToken(ctx context.Context, token string) (*entities.AuthClaims, error) {
	if m.validateFn != nil {
		return m.validateFn(ctx, token)
	}
	return nil, nil
}
func (m *mockAuthUC) Logout(_ context.Context, _ string) error {
	return nil
}

var _ usecases.AuthUsecase = (*mockAuthUC)(nil)

func errorMiddleware() fiber.Config {
	return fiber.Config{
		ErrorHandler: func(c fiber.Ctx, err error) error {
			if appErr := apperrors.AsAppError(err); appErr != nil {
				return c.Status(appErr.HTTPStatus()).JSON(fiber.Map{"error": appErr.Message})
			}
			return c.Status(500).SendString(err.Error())
		},
	}
}


func TestAuthMiddleware_MissingHeader(t *testing.T) {
	app := fiber.New(errorMiddleware())
	app.Use(AuthMiddleware(&mockAuthUC{}))
	app.Get("/protected", func(c fiber.Ctx) error { return c.SendStatus(200) })

	req, _ := http.NewRequest("GET", "/protected", nil)
	resp, _ := app.Test(req)
	assert.Equal(t, 401, resp.StatusCode)
}

func TestAuthMiddleware_EmptyBearer(t *testing.T) {
	app := fiber.New(errorMiddleware())
	app.Use(AuthMiddleware(&mockAuthUC{}))
	app.Get("/protected", func(c fiber.Ctx) error { return c.SendStatus(200) })

	req, _ := http.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer ")
	resp, _ := app.Test(req)
	assert.Equal(t, 401, resp.StatusCode)
}

func TestAuthMiddleware_InvalidToken(t *testing.T) {
	app := fiber.New(errorMiddleware())
	app.Use(AuthMiddleware(&mockAuthUC{
		validateFn: func(_ context.Context, _ string) (*entities.AuthClaims, error) {
			return nil, apperrors.ErrUnauthorized("invalid")
		},
	}))
	app.Get("/protected", func(c fiber.Ctx) error { return c.SendStatus(200) })

	req, _ := http.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer bad-token")
	resp, _ := app.Test(req)
	assert.Equal(t, 401, resp.StatusCode)
}

func TestAuthMiddleware_ValidToken(t *testing.T) {
	userID := uuid.Must(uuid.NewV7())
	teamID := uuid.Must(uuid.NewV7())

	app := fiber.New()
	app.Use(AuthMiddleware(&mockAuthUC{
		validateFn: func(_ context.Context, _ string) (*entities.AuthClaims, error) {
			return &entities.AuthClaims{UserID: userID, TeamID: teamID}, nil
		},
	}))
	app.Get("/protected", func(c fiber.Ctx) error {
		uid, _ := c.Locals(constants.ContextKeyUserID).(uuid.UUID)
		if uid != userID {
			return c.SendStatus(500)
		}
		return c.SendStatus(200)
	})

	req, _ := http.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer valid-token")
	resp, _ := app.Test(req)
	assert.Equal(t, 200, resp.StatusCode)
}
