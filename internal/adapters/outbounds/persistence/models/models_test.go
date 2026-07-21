package models

import (
	"testing"
	"time"

	"github.com/gofrs/uuid"

	"gdcpay-todolist/internal/domains/entities"
)

func TestTaskModel_ToEntity(t *testing.T) {
	id := uuid.Must(uuid.NewV7())
	ownerID := uuid.Must(uuid.NewV7())
	assigneeID := uuid.Must(uuid.NewV7())
	now := time.Now().Truncate(time.Second)

	m := &TaskModel{
		ID: id, OwnerID: ownerID, AssigneeID: &assigneeID,
		Title: "Test", Description: "Desc", Status: "pending",
		CreatedAt: now, UpdatedAt: now,
	}

	e := m.ToEntity()

	if e.ID != id {
		t.Error("ID mismatch")
	}
	if e.OwnerID != ownerID {
		t.Error("OwnerID mismatch")
	}
	if e.AssigneeID == nil || *e.AssigneeID != assigneeID {
		t.Error("AssigneeID mismatch")
	}
	if e.Title != "Test" {
		t.Error("Title mismatch")
	}
	if e.Description != "Desc" {
		t.Error("Description mismatch")
	}
	if e.Status != entities.TaskStatusPending {
		t.Errorf("Status = %s, want pending", e.Status)
	}
	if !e.CreatedAt.Equal(now) {
		t.Error("CreatedAt mismatch")
	}
}

func TestTaskModel_ToEntity_NilAssignee(t *testing.T) {
	m := &TaskModel{AssigneeID: nil}
	e := m.ToEntity()
	if e.AssigneeID != nil {
		t.Error("nil assignee should stay nil")
	}
}

func TestTaskModelFromEntity(t *testing.T) {
	id := uuid.Must(uuid.NewV7())
	ownerID := uuid.Must(uuid.NewV7())
	now := time.Now().Truncate(time.Second)

	e := &entities.Task{
		ID: id, OwnerID: ownerID, AssigneeID: nil,
		Title: "Task", Description: "D", Status: entities.TaskStatusDone,
		CreatedAt: now, UpdatedAt: now,
	}

	m := TaskModelFromEntity(e)

	if m.ID != id {
		t.Error("ID mismatch")
	}
	if m.OwnerID != ownerID {
		t.Error("OwnerID mismatch")
	}
	if m.AssigneeID != nil {
		t.Error("AssigneeID should be nil")
	}
	if m.Status != "done" {
		t.Errorf("Status = %q, want %q", m.Status, "done")
	}
}

func TestTaskModel_TableName(t *testing.T) {
	if got := (TaskModel{}).TableName(); got != "tasks" {
		t.Errorf("TableName = %q, want %q", got, "tasks")
	}
}

func TestTaskModel_RoundTrip(t *testing.T) {
	assigneeID := uuid.Must(uuid.NewV7())
	now := time.Now().Truncate(time.Second)

	e := &entities.Task{
		ID: uuid.Must(uuid.NewV7()), OwnerID: uuid.Must(uuid.NewV7()),
		AssigneeID: &assigneeID, Title: "Round", Description: "Trip",
		Status: entities.TaskStatusInProgress, CreatedAt: now, UpdatedAt: now,
	}

	m := TaskModelFromEntity(e)
	got := m.ToEntity()

	if got.ID != e.ID {
		t.Error("round-trip ID mismatch")
	}
	if *got.AssigneeID != *e.AssigneeID {
		t.Error("round-trip AssigneeID mismatch")
	}
	if got.Status != e.Status {
		t.Error("round-trip Status mismatch")
	}
}

func TestUserModel_TableName(t *testing.T) {
	if got := (UserModel{}).TableName(); got != "users" {
		t.Errorf("TableName = %q, want %q", got, "users")
	}
}

func TestUserModel_ToEntity(t *testing.T) {
	id := uuid.Must(uuid.NewV7())
	teamID := uuid.Must(uuid.NewV7())
	now := time.Now().Truncate(time.Second)

	m := &UserModel{
		ID: id, TeamID: teamID, Name: "Bagas", Email: "b@test.com",
		PasswordHash: "hash", CreatedAt: now, UpdatedAt: now,
	}

	e := m.ToEntity()

	if e.ID != id || e.TeamID != teamID || e.Name != "Bagas" || e.Email != "b@test.com" {
		t.Error("field mismatch")
	}
	if e.PasswordHash != "hash" {
		t.Error("PasswordHash mismatch")
	}
}

func TestUserModelFromEntity(t *testing.T) {
	e := &entities.User{
		ID: uuid.Must(uuid.NewV7()), TeamID: uuid.Must(uuid.NewV7()),
		Name: "Test", Email: "t@t.com", PasswordHash: "h",
	}

	m := UserModelFromEntity(e)

	if m.Name != "Test" || m.Email != "t@t.com" || m.PasswordHash != "h" {
		t.Error("field mismatch")
	}
}

func TestTeamModel_TableName(t *testing.T) {
	if got := (TeamModel{}).TableName(); got != "teams" {
		t.Errorf("TableName = %q, want %q", got, "teams")
	}
}

func TestTeamModel_RoundTrip(t *testing.T) {
	e := &entities.Team{ID: uuid.Must(uuid.NewV7()), Name: "Engineering"}
	m := TeamModelFromEntity(e)
	got := m.ToEntity()

	if got.ID != e.ID || got.Name != e.Name {
		t.Error("round-trip mismatch")
	}
}

func TestTaskLogModel_TableName(t *testing.T) {
	if got := (TaskLogModel{}).TableName(); got != "task_logs" {
		t.Errorf("TableName = %q, want %q", got, "task_logs")
	}
}

func TestTaskLogModel_RoundTrip(t *testing.T) {
	fromID := uuid.Must(uuid.NewV7())
	toID := uuid.Must(uuid.NewV7())
	now := time.Now().Truncate(time.Second)

	e := &entities.TaskLog{
		ID: uuid.Must(uuid.NewV7()), TaskID: uuid.Must(uuid.NewV7()),
		ActorUserID: uuid.Must(uuid.NewV7()),
		FromAssigneeID: &fromID, ToAssigneeID: &toID, CreatedAt: now,
	}

	m := TaskLogModelFromEntity(e)
	got := m.ToEntity()

	if got.ID != e.ID {
		t.Error("ID mismatch")
	}
	if *got.FromAssigneeID != fromID || *got.ToAssigneeID != toID {
		t.Error("assignee IDs mismatch")
	}
}
