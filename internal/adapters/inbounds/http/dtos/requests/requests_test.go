package requests

import "testing"

func TestRegisterRequest_Valid(t *testing.T) {
	r := RegisterRequest{
		TeamID: "550e8400-e29b-41d4-a716-446655440000",
		Name:   "Bagas", Email: "bagas@example.com", Password: "secret123",
	}
	if err := r.Validate(); err != nil {
		t.Errorf("should be valid: %v", err)
	}
}

func TestRegisterRequest_MissingTeamID(t *testing.T) {
	r := RegisterRequest{Name: "X", Email: "x@t.com", Password: "secret123"}
	if err := r.Validate(); err == nil {
		t.Error("should fail without team_id")
	}
}

func TestRegisterRequest_InvalidEmail(t *testing.T) {
	r := RegisterRequest{
		TeamID: "550e8400-e29b-41d4-a716-446655440000",
		Name: "X", Email: "not-an-email", Password: "secret123",
	}
	if err := r.Validate(); err == nil {
		t.Error("should fail for invalid email")
	}
}

func TestRegisterRequest_ShortPassword(t *testing.T) {
	r := RegisterRequest{
		TeamID: "550e8400-e29b-41d4-a716-446655440000",
		Name: "X", Email: "x@t.com", Password: "short",
	}
	if err := r.Validate(); err == nil {
		t.Error("should fail for short password")
	}
}

func TestRegisterRequest_MissingName(t *testing.T) {
	r := RegisterRequest{
		TeamID: "550e8400-e29b-41d4-a716-446655440000",
		Email: "x@t.com", Password: "secret123",
	}
	if err := r.Validate(); err == nil {
		t.Error("should fail without name")
	}
}

func TestLoginRequest_Valid(t *testing.T) {
	r := LoginRequest{Email: "user@example.com", Password: "pass"}
	if err := r.Validate(); err != nil {
		t.Errorf("should be valid: %v", err)
	}
}

func TestLoginRequest_MissingEmail(t *testing.T) {
	r := LoginRequest{Password: "pass"}
	if err := r.Validate(); err == nil {
		t.Error("should fail without email")
	}
}

func TestLoginRequest_MissingPassword(t *testing.T) {
	r := LoginRequest{Email: "a@b.com"}
	if err := r.Validate(); err == nil {
		t.Error("should fail without password")
	}
}

func TestCreateTaskRequest_Valid(t *testing.T) {
	r := CreateTaskRequest{Title: "Buy milk"}
	if err := r.Validate(); err != nil {
		t.Errorf("should be valid: %v", err)
	}
}

func TestCreateTaskRequest_MissingTitle(t *testing.T) {
	r := CreateTaskRequest{Description: "desc only"}
	if err := r.Validate(); err == nil {
		t.Error("should fail without title")
	}
}

func TestCreateTaskRequest_TitleTooLong(t *testing.T) {
	long := make([]byte, 256)
	for i := range long {
		long[i] = 'a'
	}
	r := CreateTaskRequest{Title: string(long)}
	if err := r.Validate(); err == nil {
		t.Error("should fail for title > 255 chars")
	}
}

func TestUpdateTaskRequest_Valid(t *testing.T) {
	r := UpdateTaskRequest{Title: "New", Status: "done"}
	if err := r.Validate(); err != nil {
		t.Errorf("should be valid: %v", err)
	}
}

func TestUpdateTaskRequest_InvalidStatus(t *testing.T) {
	r := UpdateTaskRequest{Title: "New", Status: "invalid"}
	if err := r.Validate(); err == nil {
		t.Error("should fail for invalid status")
	}
}

func TestUpdateTaskRequest_AllStatuses(t *testing.T) {
	for _, s := range []string{"pending", "in_progress", "done"} {
		r := UpdateTaskRequest{Title: "T", Status: s}
		if err := r.Validate(); err != nil {
			t.Errorf("status %q should be valid: %v", s, err)
		}
	}
}

func TestAssignTaskRequest_Valid(t *testing.T) {
	r := AssignTaskRequest{AssigneeID: "550e8400-e29b-41d4-a716-446655440000"}
	if err := r.Validate(); err != nil {
		t.Errorf("should be valid: %v", err)
	}
}

func TestAssignTaskRequest_MissingAssigneeID(t *testing.T) {
	r := AssignTaskRequest{}
	if err := r.Validate(); err == nil {
		t.Error("should fail without assignee_id")
	}
}
