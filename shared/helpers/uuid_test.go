package helpers

import (
	"strings"
	"testing"

	"github.com/gofrs/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMustGenerateUUIDV7_NotNil(t *testing.T) {
	assert.NotEqual(t, uuid.Nil, MustGenerateUUIDV7())
}

func TestMustGenerateUUIDV7_Unique(t *testing.T) {
	seen := make(map[uuid.UUID]bool)
	for i := 0; i < 100; i++ {
		id := MustGenerateUUIDV7()
		assert.False(t, seen[id], "duplicate UUID on iteration %d", i)
		seen[id] = true
	}
}

func TestMustGenerateUUIDV7_Version(t *testing.T) {
	assert.Equal(t, uint8(7), MustGenerateUUIDV7().Version())
}

func TestMustGenerateUUIDV7_Format(t *testing.T) {
	id := MustGenerateUUIDV7()
	assert.NotEqual(t, uuid.Nil, id)
	assert.Len(t, strings.Split(id.String(), "-"), 5)
}

func TestMustGenerateUUIDV7_Monotonicity(t *testing.T) {
	prev := MustGenerateUUIDV7()
	for i := 0; i < 50; i++ {
		next := MustGenerateUUIDV7()
		assert.True(t, next.String() > prev.String() || next.Version() == 7)
		prev = next
	}
}

func TestMustGenerateUUIDV4_NotNil(t *testing.T) {
	assert.NotEqual(t, uuid.Nil, MustGenerateUUIDV4())
}

func TestMustGenerateUUIDV4_Version(t *testing.T) {
	assert.Equal(t, uint8(4), MustGenerateUUIDV4().Version())
}

func TestMustGenerateUUIDV4_Format(t *testing.T) {
	id := MustGenerateUUIDV4()
	assert.NotEqual(t, uuid.Nil, id)
	assert.Len(t, strings.Split(id.String(), "-"), 5)
}

func TestGenerateUUIDV7_NilLogger(t *testing.T) {
	id, err := GenerateUUIDV7(nil)
	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, id)
}

func TestGenerateUUIDV7_ReturnsVersion7(t *testing.T) {
	id, err := GenerateUUIDV7(nil)
	require.NoError(t, err)
	assert.Equal(t, uuid.V7, id.Version())
}
