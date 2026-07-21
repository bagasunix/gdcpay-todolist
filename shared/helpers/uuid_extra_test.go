package helpers

import (
	"testing"

	"github.com/gofrs/uuid"
	"github.com/phuslu/log"
)

func TestGenerateUUIDV7_WithLogger(t *testing.T) {
	logger := &log.Logger{}
	id, err := GenerateUUIDV7(logger)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id == uuid.Nil {
		t.Error("should not return Nil UUID")
	}
	if id.Version() != 7 {
		t.Errorf("version = %d, want 7", id.Version())
	}
}

func TestMustGenerateUUIDV4_Unique(t *testing.T) {
	seen := make(map[uuid.UUID]bool)
	for i := 0; i < 50; i++ {
		id := MustGenerateUUIDV4()
		if seen[id] {
			t.Fatal("duplicate UUID v4")
		}
		seen[id] = true
	}
}

func TestMustGenerateUUIDV7_Multiple(t *testing.T) {
	ids := make([]uuid.UUID, 50)
	for i := range ids {
		ids[i] = MustGenerateUUIDV7()
	}
	for i := 0; i < len(ids); i++ {
		for j := i + 1; j < len(ids); j++ {
			if ids[i] == ids[j] {
				t.Fatalf("duplicate at %d and %d", i, j)
			}
		}
	}
}
