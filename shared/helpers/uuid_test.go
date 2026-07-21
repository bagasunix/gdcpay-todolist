package helpers

import (
	"testing"

	"github.com/gofrs/uuid"
)

func TestMustGenerateUUIDV7_NotNil(t *testing.T) {
	id := MustGenerateUUIDV7()
	if id == uuid.Nil {
		t.Error("should not return Nil UUID")
	}
}

func TestMustGenerateUUIDV7_Unique(t *testing.T) {
	seen := make(map[uuid.UUID]bool)
	for i := 0; i < 100; i++ {
		id := MustGenerateUUIDV7()
		if seen[id] {
			t.Fatalf("duplicate UUID on iteration %d", i)
		}
		seen[id] = true
	}
}

func TestMustGenerateUUIDV7_Version(t *testing.T) {
	id := MustGenerateUUIDV7()
	version := id.Version()
	if version != 7 {
		t.Errorf("got version %d, want 7", version)
	}
}

func TestMustGenerateUUIDV4_NotNil(t *testing.T) {
	id := MustGenerateUUIDV4()
	if id == uuid.Nil {
		t.Error("should not return Nil UUID")
	}
}

func TestMustGenerateUUIDV4_Version(t *testing.T) {
	id := MustGenerateUUIDV4()
	version := id.Version()
	if version != 4 {
		t.Errorf("got version %d, want 4", version)
	}
}

func TestGenerateUUIDV7_NilLogger(t *testing.T) {
	id, err := GenerateUUIDV7(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id == uuid.Nil {
		t.Error("should not return Nil UUID")
	}
}
