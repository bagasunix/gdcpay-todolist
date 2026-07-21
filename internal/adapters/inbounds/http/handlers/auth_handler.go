package handlers

import (
	"github.com/gofiber/fiber/v3"

	"gdcpay-todolist/internal/adapters/inbounds/http/dtos/requests"
	"gdcpay-todolist/internal/adapters/inbounds/http/dtos/responses"
	"gdcpay-todolist/internal/application/mappers"
	"gdcpay-todolist/internal/application/usecases"
	"gdcpay-todolist/shared/constants"
	apperrors "gdcpay-todolist/shared/errors"
)

type AuthHandler struct {
	uc usecases.AuthUsecase
}

func NewAuthHandler(uc usecases.AuthUsecase) *AuthHandler {
	return &AuthHandler{uc: uc}
}

func (h *AuthHandler) Register(c fiber.Ctx) error {
	var req requests.RegisterRequest
	if err := c.Bind().JSON(&req); err != nil {
		return apperrors.ErrBadRequest("invalid request body")
	}
	if err := req.Validate(); err != nil {
		return apperrors.ErrValidation("validation failed", err)
	}

	input, err := mappers.ToRegisterInput(req)
	if err != nil {
		return err
	}

	output, err := h.uc.Register(c.Context(), input)
	if err != nil {
		return err
	}
	return responses.Created(c, mappers.ToRegisterResponse(output))
}

func (h *AuthHandler) Login(c fiber.Ctx) error {
	var req requests.LoginRequest
	if err := c.Bind().JSON(&req); err != nil {
		return apperrors.ErrBadRequest("invalid request body")
	}
	if err := req.Validate(); err != nil {
		return apperrors.ErrValidation("validation failed", err)
	}

	output, err := h.uc.Login(c.Context(), mappers.ToLoginInput(req))
	if err != nil {
		return err
	}
	return responses.OK(c, mappers.ToLoginResponse(output))
}

func (h *AuthHandler) Logout(c fiber.Ctx) error {
	sessionID, _ := c.Locals(constants.ContextKeySessionID).(string)
	if err := h.uc.Logout(c.Context(), sessionID); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}
