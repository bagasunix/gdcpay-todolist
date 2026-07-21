package errors

import (
	"errors"
	"testing"

	"gdcpay-todolist/shared/constants"
)

func TestErrDatabase(t *testing.T) {
	inner := errors.New("connection refused")
	err := ErrDatabase(inner)

	if err.Code != constants.ErrCodeDatabase {
		t.Errorf("code = %s, want DATABASE_ERROR", err.Code)
	}
	if err.Err != inner {
		t.Error("should wrap inner error")
	}
}

func TestErrCache(t *testing.T) {
	inner := errors.New("redis timeout")
	err := ErrCache(inner)

	if err.Code != constants.ErrCodeCache {
		t.Errorf("code = %s, want CACHE_ERROR", err.Code)
	}
	if err.Err != inner {
		t.Error("should wrap inner error")
	}
}
