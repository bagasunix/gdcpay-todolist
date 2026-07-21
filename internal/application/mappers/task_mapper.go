package mappers

import (
	"github.com/gofrs/uuid"

	"gdcpay-todolist/internal/adapters/inbounds/http/dtos/requests"
	"gdcpay-todolist/internal/adapters/inbounds/http/dtos/responses"
	appdtos "gdcpay-todolist/internal/application/dtos"
	"gdcpay-todolist/internal/domains/entities"
	"gdcpay-todolist/internal/domains/repositories"
)

func ToCreateTaskInput(req requests.CreateTaskRequest, userID uuid.UUID, idemKey string) appdtos.CreateTaskInput {
	return appdtos.CreateTaskInput{IdempotencyKey: idemKey, UserID: userID, Title: req.Title, Description: req.Description}
}

func ToUpdateTaskInput(req requests.UpdateTaskRequest, userID, taskID uuid.UUID) appdtos.UpdateTaskInput {
	return appdtos.UpdateTaskInput{
		UserID: userID, TaskID: taskID, Title: req.Title, Description: req.Description, Status: req.Status,
	}
}

func ToTaskOutput(t *entities.Task) appdtos.TaskOutput {
	return appdtos.TaskOutput{
		ID: t.ID, OwnerID: t.OwnerID, AssigneeID: t.AssigneeID,
		Title: t.Title, Description: t.Description, Status: string(t.Status),
		CreatedAt: t.CreatedAt, UpdatedAt: t.UpdatedAt,
	}
}

func ToTaskOutputs(tasks []*entities.Task) []appdtos.TaskOutput {
	out := make([]appdtos.TaskOutput, len(tasks))
	for i, t := range tasks {
		out[i] = ToTaskOutput(t)
	}
	return out
}

func ToListTasksOutput(result repositories.SliceResult[*entities.Task]) appdtos.ListTasksOutput {
	return appdtos.ListTasksOutput{
		Tasks:      ToTaskOutputs(result.Value),
		Total:      result.Total,
		Page:       result.Page,
		Limit:      result.PageSize,
		TotalPages: result.TotalPages,
		HasNext:    result.HasNext,
		HasPrev:    result.HasPrev,
	}
}

func ToTaskResponse(output appdtos.TaskOutput) responses.TaskResponse {
	var assigneeID *string
	if output.AssigneeID != nil {
		s := output.AssigneeID.String()
		assigneeID = &s
	}
	return responses.TaskResponse{
		ID: output.ID.String(), OwnerID: output.OwnerID.String(), AssigneeID: assigneeID,
		Title: output.Title, Description: output.Description, Status: output.Status,
		CreatedAt: output.CreatedAt, UpdatedAt: output.UpdatedAt,
	}
}

func ToTaskResponses(outputs []appdtos.TaskOutput) []responses.TaskResponse {
	out := make([]responses.TaskResponse, len(outputs))
	for i, o := range outputs {
		out[i] = ToTaskResponse(o)
	}
	return out
}

func ToPaginationMeta(output appdtos.ListTasksOutput) responses.PaginationMeta {
	return responses.PaginationMeta{
		Page: output.Page, PageSize: output.Limit, Total: output.Total,
		TotalPages: output.TotalPages, HasNext: output.HasNext, HasPrev: output.HasPrev,
	}
}
