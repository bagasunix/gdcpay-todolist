package middlewares

import (
	"strings"

	"github.com/gofiber/fiber/v3"

	"gdcpay-todolist/internal/application/usecases"
	"gdcpay-todolist/shared/constants"
	apperrors "gdcpay-todolist/shared/errors"
)

func AuthMiddleware(authUC usecases.AuthUsecase) fiber.Handler {
	return func(c fiber.Ctx) error {
		header := c.Get("Authorization")
		token, ok := strings.CutPrefix(header, "Bearer ")
		if !ok || token == "" {
			return apperrors.ErrUnauthorized("missing or invalid authorization header")
		}

		claims, err := authUC.ValidateToken(c.Context(), token)
		if err != nil {
			return err
		}

		c.Locals(constants.ContextKeyUserID, claims.UserID)
		c.Locals(constants.ContextKeyTeamID, claims.TeamID)
		c.Locals(constants.ContextKeySessionID, claims.ID)
		return c.Next()
	}
}
