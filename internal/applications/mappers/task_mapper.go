package mappers

import (
	"gdcpay-todolist/internal/adapters/inbounds/http/dtos/responses"
	appdtos "gdcpay-todolist/internal/applications/dtos"
	"gdcpay-todolist/internal/domains/entities"
	"gdcpay-todolist/internal/domains/repositories"
)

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
