package mappers

import (
	"testing"
	"time"

	"github.com/gofrs/uuid"

	"gdcpay-todolist/internal/adapters/inbounds/http/dtos/requests"
	appdtos "gdcpay-todolist/internal/application/dtos"
	"gdcpay-todolist/internal/domains/entities"
)

func TestToRegisterInput_Valid(t *testing.T) {
	teamID := uuid.Must(uuid.NewV7())
	req := requests.RegisterRequest{
		TeamID: teamID.String(), Name: "Bagas", Email: "b@test.com", Password: "secret123",
	}

	got, err := ToRegisterInput(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.TeamID != teamID {
		t.Error("TeamID mismatch")
	}
	if got.Name != "Bagas" || got.Email != "b@test.com" {
		t.Error("fields mismatch")
	}
}

func TestToRegisterInput_InvalidUUID(t *testing.T) {
	req := requests.RegisterRequest{TeamID: "not-a-uuid"}
	_, err := ToRegisterInput(req)
	if err == nil {
		t.Error("should fail for invalid UUID")
	}
}

func TestToLoginInput(t *testing.T) {
	req := requests.LoginRequest{Email: "a@b.com", Password: "pass"}
	got := ToLoginInput(req)

	if got.Email != "a@b.com" || got.Password != "pass" {
		t.Error("fields mismatch")
	}
}

func TestToRegisterOutput(t *testing.T) {
	user := &entities.User{
		ID: uuid.Must(uuid.NewV7()), TeamID: uuid.Must(uuid.NewV7()),
		Name: "Test", Email: "t@t.com",
	}

	out := ToRegisterOutput(user)

	if out.ID != user.ID || out.TeamID != user.TeamID {
		t.Error("IDs mismatch")
	}
	if out.Name != "Test" || out.Email != "t@t.com" {
		t.Error("fields mismatch")
	}
}

func TestToLoginOutput(t *testing.T) {
	user := &entities.User{
		ID: uuid.Must(uuid.NewV7()), TeamID: uuid.Must(uuid.NewV7()),
	}

	out := ToLoginOutput("token123", 24*time.Hour, user)

	if out.AccessToken != "token123" {
		t.Errorf("AccessToken = %q", out.AccessToken)
	}
	if out.TokenType != "Bearer" {
		t.Errorf("TokenType = %q", out.TokenType)
	}
	if out.ExpiresIn != 86400 {
		t.Errorf("ExpiresIn = %d, want 86400", out.ExpiresIn)
	}
	if out.UserID != user.ID || out.TeamID != user.TeamID {
		t.Error("IDs mismatch")
	}
}

func TestToRegisterResponse(t *testing.T) {
	out := appdtos.RegisterOutput{
		ID: uuid.Must(uuid.NewV7()), TeamID: uuid.Must(uuid.NewV7()),
		Name: "Bagas", Email: "b@test.com",
	}

	resp := ToRegisterResponse(out)

	if resp.ID != out.ID.String() {
		t.Errorf("ID = %q, want %q", resp.ID, out.ID.String())
	}
	if resp.Name != "Bagas" || resp.Email != "b@test.com" {
		t.Error("fields mismatch")
	}
}

func TestToLoginResponse(t *testing.T) {
	out := appdtos.LoginOutput{
		AccessToken: "abc", TokenType: "Bearer", ExpiresIn: 3600,
	}

	resp := ToLoginResponse(out)

	if resp.AccessToken != "abc" || resp.TokenType != "Bearer" || resp.ExpiresIn != 3600 {
		t.Error("fields mismatch")
	}
}
