package helpers

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHashPassword_Success(t *testing.T) {
	hash, err := HashPassword("secret123")
	require.NoError(t, err)
	assert.NotEmpty(t, hash)
	assert.NotEqual(t, "secret123", hash)
}

func TestHashPassword_DifferentInputs(t *testing.T) {
	h1, _ := HashPassword("pass1")
	h2, _ := HashPassword("pass2")
	assert.NotEqual(t, h1, h2)
}

func TestComparePassword_Match(t *testing.T) {
	hash, _ := HashPassword("mypassword")
	assert.NoError(t, ComparePassword(hash, "mypassword"))
}

func TestComparePassword_Mismatch(t *testing.T) {
	hash, _ := HashPassword("correct")
	assert.Error(t, ComparePassword(hash, "wrong"))
}

func TestHashPassword_EmptyString(t *testing.T) {
	hash, err := HashPassword("")
	require.NoError(t, err)
	assert.NoError(t, ComparePassword(hash, ""))
}

func TestHashPassword_BcryptPrefix(t *testing.T) {
	hash, err := HashPassword("testpassword")
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(hash, "$2a$"))
}

func TestComparePassword_LongPassword(t *testing.T) {
	longPass := strings.Repeat("a", 72)
	hash, err := HashPassword(longPass)
	require.NoError(t, err)
	assert.NoError(t, ComparePassword(hash, longPass))
}

func TestComparePassword_InvalidHashFormat(t *testing.T) {
	assert.Error(t, ComparePassword("not-a-hash", "password"))
}

func TestHashPassword_SpecialCharacters(t *testing.T) {
	special := "p@$$w0rd!#%^&*()_+-=[]{}|;':\",./<>?"
	hash, err := HashPassword(special)
	require.NoError(t, err)
	assert.NoError(t, ComparePassword(hash, special))
}

func TestHashPassword_UnicodeCharacters(t *testing.T) {
	unicodePass := "パスワード123🔒"
	hash, err := HashPassword(unicodePass)
	require.NoError(t, err)
	assert.NoError(t, ComparePassword(hash, unicodePass))
}
