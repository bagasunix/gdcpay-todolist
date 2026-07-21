package errors

import (
	"errors"
	"testing"

	"gdcpay-todolist/shared/constants"
)

func TestAppError_Error(t *testing.T) {
	err := &AppError{Code: constants.ErrCodeBadRequest, Message: "invalid input"}

	got := err.Error()
	if got != "[BAD_REQUEST] invalid input" {
		t.Errorf("got %q, want %q", got, "[BAD_REQUEST] invalid input")
	}
}

func TestAppError_Error_WithWrappedErr(t *testing.T) {
	inner := errors.New("disk full")
	err := &AppError{Code: constants.ErrCodeInternal, Message: "internal server error", Err: inner}

	got := err.Error()
	if got != "[INTERNAL_SERVER_ERROR] internal server error: disk full" {
		t.Errorf("got %q", got)
	}
}

func TestAppError_Unwrap(t *testing.T) {
	inner := errors.New("original")
	err := &AppError{Err: inner}

	if err.Unwrap() != inner {
		t.Error("Unwrap should return inner error")
	}
}

func TestAppError_Unwrap_Nil(t *testing.T) {
	err := &AppError{}
	if err.Unwrap() != nil {
		t.Error("Unwrap should return nil when no inner error")
	}
}

func TestAppError_HTTPStatus(t *testing.T) {
	tests := []struct {
		code   constants.ErrorCode
		status int
	}{
		{constants.ErrCodeBadRequest, 400},
		{constants.ErrCodeValidation, 422},
		{constants.ErrCodeUnauthorized, 401},
		{constants.ErrCodeForbidden, 403},
		{constants.ErrCodeNotFound, 404},
		{constants.ErrCodeConflict, 409},
		{constants.ErrCodeTooManyRequests, 429},
		{constants.ErrCodeInternal, 500},
		{constants.ErrCodeDatabase, 500},
		{constants.ErrCodeCache, 500},
		{constants.ErrCodeTimeout, 504},
	}

	for _, tt := range tests {
		err := &AppError{Code: tt.code}
		if got := err.HTTPStatus(); got != tt.status {
			t.Errorf("code %s: got status %d, want %d", tt.code, got, tt.status)
		}
	}
}

func TestAppError_HTTPStatus_Unknown(t *testing.T) {
	err := &AppError{Code: "UNKNOWN"}
	if got := err.HTTPStatus(); got != 500 {
		t.Errorf("unknown code should return 500, got %d", got)
	}
}

func TestAppError_WithDetails(t *testing.T) {
	err := ErrValidation("bad field", map[string]string{"name": "required"})
	if err.Details == nil {
		t.Error("WithDetails should set details")
	}
}

func TestAppError_WithDebug(t *testing.T) {
	err := ErrInternal(errors.New("boom"))
	err.WithDebug("query", "SELECT 1")
	if err.DebugData["query"] != "SELECT 1" {
		t.Error("WithDebug should set debug data")
	}
}

func TestAppError_WithDebug_Chained(t *testing.T) {
	err := ErrInternal(errors.New("boom"))
	err.WithDebug("a", 1).WithDebug("b", 2)
	if len(err.DebugData) != 2 {
		t.Errorf("expected 2 debug entries, got %d", len(err.DebugData))
	}
}

func TestAppError_Is(t *testing.T) {
	a := ErrBadRequest("one")
	b := ErrBadRequest("two")
	c := ErrForbidden("three")

	if !a.Is(b) {
		t.Error("same code should match")
	}
	if a.Is(c) {
		t.Error("different code should not match")
	}
}

func TestAppError_Is_NonAppError(t *testing.T) {
	a := ErrBadRequest("x")
	if a.Is(errors.New("plain")) {
		t.Error("should not match non-AppError")
	}
}

func TestAsAppError(t *testing.T) {
	appErr := ErrNotFound("user")
	got := AsAppError(appErr)
	if got == nil || got.Code != constants.ErrCodeNotFound {
		t.Error("AsAppError should extract AppError")
	}
}

func TestAsAppError_NonAppError(t *testing.T) {
	got := AsAppError(errors.New("plain"))
	if got != nil {
		t.Error("should return nil for non-AppError")
	}
}

func TestIsCode(t *testing.T) {
	err := ErrConflict("dup")
	if !IsCode(err, constants.ErrCodeConflict) {
		t.Error("should match code")
	}
	if IsCode(err, constants.ErrCodeBadRequest) {
		t.Error("should not match different code")
	}
}

func TestIsCode_NonAppError(t *testing.T) {
	if IsCode(errors.New("plain"), constants.ErrCodeInternal) {
		t.Error("non-AppError should never match")
	}
}

func TestErrConstructors(t *testing.T) {
	tests := []struct {
		name string
		err  *AppError
		code constants.ErrorCode
	}{
		{"BadRequest", ErrBadRequest("bad"), constants.ErrCodeBadRequest},
		{"Unauthorized", ErrUnauthorized("no"), constants.ErrCodeUnauthorized},
		{"Forbidden", ErrForbidden("no"), constants.ErrCodeForbidden},
		{"Conflict", ErrConflict("dup"), constants.ErrCodeConflict},
		{"TooManyRequests", ErrTooManyRequests("slow"), constants.ErrCodeTooManyRequests},
		{"Timeout", ErrTimeout("late"), constants.ErrCodeTimeout},
	}

	for _, tt := range tests {
		if tt.err.Code != tt.code {
			t.Errorf("%s: got code %s, want %s", tt.name, tt.err.Code, tt.code)
		}
	}
}

func TestErrNotFound_Message(t *testing.T) {
	err := ErrNotFound("task")
	if err.Message != "task not found" {
		t.Errorf("got %q, want %q", err.Message, "task not found")
	}
}

func TestErrInternal_WrapsOriginal(t *testing.T) {
	original := errors.New("pg: connection refused")
	err := ErrInternal(original)
	if err.Err != original {
		t.Error("ErrInternal should wrap original error")
	}
	if err.Code != constants.ErrCodeInternal {
		t.Errorf("got code %s", err.Code)
	}
}
