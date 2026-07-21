package handlers

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofrs/uuid"

	"gdcpay-todolist/internal/adapters/inbounds/http/dtos/requests"
	"gdcpay-todolist/internal/adapters/inbounds/http/dtos/responses"
	appdtos "gdcpay-todolist/internal/application/dtos"
	"gdcpay-todolist/internal/application/mappers"
	"gdcpay-todolist/internal/application/usecases"
	"gdcpay-todolist/shared/constants"
	apperrors "gdcpay-todolist/shared/errors"
)

type TaskHandler struct {
	uc usecases.TaskUsecase
}

func NewTaskHandler(uc usecases.TaskUsecase) *TaskHandler {
	return &TaskHandler{uc: uc}
}

func userIDFromContext(c fiber.Ctx) uuid.UUID {
	id, _ := c.Locals(constants.ContextKeyUserID).(uuid.UUID)
	return id
}

func (h *TaskHandler) Create(c fiber.Ctx) error {
	idemKey := c.Get("Idempotency-Key")
	if idemKey == "" {
		return apperrors.ErrBadRequest("Idempotency-Key header is required")
	}
	if _, err := uuid.FromString(idemKey); err != nil {
		return apperrors.ErrBadRequest("Idempotency-Key must be a valid UUID")
	}

	var req requests.CreateTaskRequest
	if err := c.Bind().JSON(&req); err != nil {
		return apperrors.ErrBadRequest("invalid request body")
	}
	if err := req.Validate(); err != nil {
		return apperrors.ErrValidation("validation failed", err)
	}

	output, err := h.uc.CreateTask(c.Context(), mappers.ToCreateTaskInput(req, userIDFromContext(c), idemKey))
	if err != nil {
		return err
	}
	return responses.Created(c, mappers.ToTaskResponse(output))
}

func (h *TaskHandler) List(c fiber.Ctx) error {
	input := appdtos.ListTasksInput{
		UserID: userIDFromContext(c),
		Status: c.Query("status"),
		Search: c.Query("search"),
		Page:   fiber.Query(c, "page", 1),
		Limit:  fiber.Query(c, "limit", 10),
	}

	output, err := h.uc.ListTasks(c.Context(), input)
	if err != nil {
		return err
	}
	return responses.OKPaginated(c, mappers.ToTaskResponses(output.Tasks), mappers.ToPaginationMeta(output))
}

func (h *TaskHandler) Get(c fiber.Ctx) error {
	taskID, err := uuid.FromString(c.Params("id"))
	if err != nil {
		return apperrors.ErrBadRequest("invalid task id")
	}

	output, err := h.uc.GetTask(c.Context(), appdtos.GetTaskInput{UserID: userIDFromContext(c), TaskID: taskID})
	if err != nil {
		return err
	}
	return responses.OK(c, mappers.ToTaskResponse(output))
}

func (h *TaskHandler) Update(c fiber.Ctx) error {
	taskID, err := uuid.FromString(c.Params("id"))
	if err != nil {
		return apperrors.ErrBadRequest("invalid task id")
	}

	var req requests.UpdateTaskRequest
	if err := c.Bind().JSON(&req); err != nil {
		return apperrors.ErrBadRequest("invalid request body")
	}
	if err := req.Validate(); err != nil {
		return apperrors.ErrValidation("validation failed", err)
	}

	output, err := h.uc.UpdateTask(c.Context(), mappers.ToUpdateTaskInput(req, userIDFromContext(c), taskID))
	if err != nil {
		return err
	}
	return responses.OK(c, mappers.ToTaskResponse(output))
}

func (h *TaskHandler) Delete(c fiber.Ctx) error {
	taskID, err := uuid.FromString(c.Params("id"))
	if err != nil {
		return apperrors.ErrBadRequest("invalid task id")
	}

	if err := h.uc.DeleteTask(c.Context(), appdtos.DeleteTaskInput{UserID: userIDFromContext(c), TaskID: taskID}); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *TaskHandler) Assign(c fiber.Ctx) error {
	taskID, err := uuid.FromString(c.Params("id"))
	if err != nil {
		return apperrors.ErrBadRequest("invalid task id")
	}

	var req requests.AssignTaskRequest
	if err := c.Bind().JSON(&req); err != nil {
		return apperrors.ErrBadRequest("invalid request body")
	}
	if err := req.Validate(); err != nil {
		return apperrors.ErrValidation("validation failed", err)
	}

	assigneeID, err := uuid.FromString(req.AssigneeID)
	if err != nil {
		return apperrors.ErrBadRequest("invalid assignee_id")
	}

	output, err := h.uc.AssignTask(c.Context(), appdtos.AssignTaskInput{
		ActorUserID: userIDFromContext(c), TaskID: taskID, NewAssigneeID: assigneeID,
	})
	if err != nil {
		return err
	}
	return responses.OK(c, mappers.ToTaskResponse(output))
}
