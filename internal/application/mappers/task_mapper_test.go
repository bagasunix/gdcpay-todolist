package mappers

import (
	"testing"
	"time"

	"github.com/gofrs/uuid"

	"gdcpay-todolist/internal/adapters/inbounds/http/dtos/requests"
	appdtos "gdcpay-todolist/internal/application/dtos"
	"gdcpay-todolist/internal/domains/entities"
	"gdcpay-todolist/internal/domains/repositories"
)

func TestToCreateTaskInput(t *testing.T) {
	req := requests.CreateTaskRequest{Title: "Buy milk", Description: "from store"}
	userID := uuid.Must(uuid.NewV7())

	got := ToCreateTaskInput(req, userID, "idem-key-1")

	if got.IdempotencyKey != "idem-key-1" {
		t.Errorf("IdempotencyKey = %q", got.IdempotencyKey)
	}
	if got.UserID != userID {
		t.Error("UserID mismatch")
	}
	if got.Title != "Buy milk" || got.Description != "from store" {
		t.Error("title/description mismatch")
	}
}

func TestToUpdateTaskInput(t *testing.T) {
	req := requests.UpdateTaskRequest{Title: "New", Description: "Desc", Status: "done"}
	userID := uuid.Must(uuid.NewV7())
	taskID := uuid.Must(uuid.NewV7())

	got := ToUpdateTaskInput(req, userID, taskID)

	if got.UserID != userID || got.TaskID != taskID {
		t.Error("IDs mismatch")
	}
	if got.Title != "New" || got.Status != "done" {
		t.Error("fields mismatch")
	}
}

func TestToTaskOutput(t *testing.T) {
	id := uuid.Must(uuid.NewV7())
	ownerID := uuid.Must(uuid.NewV7())
	assigneeID := uuid.Must(uuid.NewV7())
	now := time.Now().Truncate(time.Second)

	task := &entities.Task{
		ID: id, OwnerID: ownerID, AssigneeID: &assigneeID,
		Title: "T", Description: "D", Status: entities.TaskStatusPending,
		CreatedAt: now, UpdatedAt: now,
	}

	out := ToTaskOutput(task)

	if out.ID != id || out.OwnerID != ownerID {
		t.Error("IDs mismatch")
	}
	if out.AssigneeID == nil || *out.AssigneeID != assigneeID {
		t.Error("AssigneeID mismatch")
	}
	if out.Status != "pending" {
		t.Errorf("Status = %q, want %q", out.Status, "pending")
	}
}

func TestToTaskOutput_NilAssignee(t *testing.T) {
	task := &entities.Task{AssigneeID: nil}
	out := ToTaskOutput(task)
	if out.AssigneeID != nil {
		t.Error("nil assignee should stay nil")
	}
}

func TestToTaskOutputs(t *testing.T) {
	tasks := []*entities.Task{
		{ID: uuid.Must(uuid.NewV7()), Title: "A"},
		{ID: uuid.Must(uuid.NewV7()), Title: "B"},
	}

	out := ToTaskOutputs(tasks)

	if len(out) != 2 {
		t.Fatalf("len = %d, want 2", len(out))
	}
	if out[0].Title != "A" || out[1].Title != "B" {
		t.Error("titles mismatch")
	}
}

func TestToTaskOutputs_Empty(t *testing.T) {
	out := ToTaskOutputs([]*entities.Task{})
	if len(out) != 0 {
		t.Errorf("len = %d, want 0", len(out))
	}
}

func TestToListTasksOutput(t *testing.T) {
	tasks := []*entities.Task{
		{ID: uuid.Must(uuid.NewV7()), Title: "X"},
	}
	sr := repositories.NewSliceResult(tasks, int64(5), 1, 2)

	out := ToListTasksOutput(sr)

	if len(out.Tasks) != 1 {
		t.Errorf("Tasks len = %d", len(out.Tasks))
	}
	if out.Total != 5 {
		t.Errorf("Total = %d, want 5", out.Total)
	}
	if out.Page != 1 {
		t.Errorf("Page = %d", out.Page)
	}
	if out.Limit != 2 {
		t.Errorf("Limit = %d", out.Limit)
	}
	if out.TotalPages != 3 {
		t.Errorf("TotalPages = %d", out.TotalPages)
	}
	if !out.HasNext {
		t.Error("should have next")
	}
	if out.HasPrev {
		t.Error("should not have prev")
	}
}

func TestToTaskResponse(t *testing.T) {
	id := uuid.Must(uuid.NewV7())
	ownerID := uuid.Must(uuid.NewV7())
	assigneeID := uuid.Must(uuid.NewV7())
	now := time.Now().Truncate(time.Second)

	out := appdtos.TaskOutput{
		ID: id, OwnerID: ownerID, AssigneeID: &assigneeID,
		Title: "T", Description: "D", Status: "pending",
		CreatedAt: now, UpdatedAt: now,
	}

	resp := ToTaskResponse(out)

	if resp.ID != id.String() {
		t.Errorf("ID = %q, want %q", resp.ID, id.String())
	}
	if resp.OwnerID != ownerID.String() {
		t.Error("OwnerID mismatch")
	}
	if resp.AssigneeID == nil || *resp.AssigneeID != assigneeID.String() {
		t.Error("AssigneeID mismatch")
	}
	if resp.Title != "T" || resp.Status != "pending" {
		t.Error("fields mismatch")
	}
}

func TestToTaskResponse_NilAssignee(t *testing.T) {
	resp := ToTaskResponse(appdtos.TaskOutput{AssigneeID: nil})
	if resp.AssigneeID != nil {
		t.Error("nil assignee should stay nil in response")
	}
}

func TestToTaskResponses(t *testing.T) {
	outputs := []appdtos.TaskOutput{
		{ID: uuid.Must(uuid.NewV7()), Title: "A"},
		{ID: uuid.Must(uuid.NewV7()), Title: "B"},
	}

	resps := ToTaskResponses(outputs)
	if len(resps) != 2 {
		t.Fatalf("len = %d, want 2", len(resps))
	}
	if resps[0].Title != "A" || resps[1].Title != "B" {
		t.Error("titles mismatch")
	}
}

func TestToPaginationMeta(t *testing.T) {
	out := appdtos.ListTasksOutput{
		Page: 2, Limit: 10, Total: 25, TotalPages: 3, HasNext: true, HasPrev: true,
	}

	meta := ToPaginationMeta(out)

	if meta.Page != 2 || meta.PageSize != 10 || meta.Total != 25 {
		t.Error("basic fields mismatch")
	}
	if meta.TotalPages != 3 {
		t.Errorf("TotalPages = %d", meta.TotalPages)
	}
	if !meta.HasNext || !meta.HasPrev {
		t.Error("pagination flags mismatch")
	}
}
