package cache

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gdcpay-todolist/internal/domains/repositories"
	"gdcpay-todolist/shared/constants"
)

func setupIdempRepo(t *testing.T) (repositories.IdempotencyRepository, *miniredis.Miniredis) {
	t.Helper()
	mr := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	return NewIdempotencyRepository(client), mr
}

func TestIdempotencyRepository_TryLock_Acquired(t *testing.T) {
	repo, _ := setupIdempRepo(t)

	ok, err := repo.TryLock(context.Background(), "req-1", 10*time.Second)
	require.NoError(t, err)
	assert.True(t, ok)
}

func TestIdempotencyRepository_TryLock_AlreadyHeld(t *testing.T) {
	repo, _ := setupIdempRepo(t)

	ok, err := repo.TryLock(context.Background(), "req-1", 10*time.Second)
	require.NoError(t, err)
	assert.True(t, ok)

	ok, err = repo.TryLock(context.Background(), "req-1", 10*time.Second)
	require.NoError(t, err)
	assert.False(t, ok)
}

func TestIdempotencyRepository_Unlock(t *testing.T) {
	repo, _ := setupIdempRepo(t)

	_, err := repo.TryLock(context.Background(), "req-1", 10*time.Second)
	require.NoError(t, err)

	err = repo.Unlock(context.Background(), "req-1")
	require.NoError(t, err)

	ok, err := repo.TryLock(context.Background(), "req-1", 10*time.Second)
	require.NoError(t, err)
	assert.True(t, ok)
}

func TestIdempotencyRepository_Unlock_NonExistent(t *testing.T) {
	repo, _ := setupIdempRepo(t)

	err := repo.Unlock(context.Background(), "nonexistent")
	require.NoError(t, err)
}

func TestIdempotencyRepository_Lookup_Hit(t *testing.T) {
	repo, mr := setupIdempRepo(t)

	resp := idempotencyResponse{StatusCode: 200, Body: []byte(`{"ok":true}`)}
	data, err := json.Marshal(resp)
	require.NoError(t, err)

	key := constants.PrefixRedis + ":" + constants.IdempotencyResponseKeyPrefix + "req-1"
	mr.Set(key, string(data))

	body, statusCode, found, err := repo.Lookup(context.Background(), "req-1")
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, 200, statusCode)
	assert.Equal(t, []byte(`{"ok":true}`), body)
}

func TestIdempotencyRepository_Lookup_Miss(t *testing.T) {
	repo, _ := setupIdempRepo(t)

	body, statusCode, found, err := repo.Lookup(context.Background(), "missing")
	require.NoError(t, err)
	assert.False(t, found)
	assert.Nil(t, body)
	assert.Equal(t, 0, statusCode)
}

func TestIdempotencyRepository_Lookup_InvalidJSON(t *testing.T) {
	repo, mr := setupIdempRepo(t)

	key := constants.PrefixRedis + ":" + constants.IdempotencyResponseKeyPrefix + "bad"
	mr.Set(key, "not-json")

	_, _, _, err := repo.Lookup(context.Background(), "bad")
	require.Error(t, err)
}

func TestIdempotencyRepository_Cache_Success(t *testing.T) {
	repo, _ := setupIdempRepo(t)

	body := []byte(`{"created":true}`)
	err := repo.Cache(context.Background(), "req-1", 201, body, 1*time.Hour)
	require.NoError(t, err)

	stored, statusCode, found, err := repo.Lookup(context.Background(), "req-1")
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, 201, statusCode)
	assert.Equal(t, body, stored)
}

func TestIdempotencyRepository_Cache_LookupRoundTrip(t *testing.T) {
	repo, _ := setupIdempRepo(t)

	original := []byte(`{"data":"hello","count":42}`)
	err := repo.Cache(context.Background(), "key-abc", 200, original, 30*time.Second)
	require.NoError(t, err)

	body, statusCode, found, err := repo.Lookup(context.Background(), "key-abc")
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, 200, statusCode)
	assert.Equal(t, original, body)
}

func TestIdempotencyRepository_Cache_Expiry(t *testing.T) {
	repo, mr := setupIdempRepo(t)

	body := []byte(`{"temp":true}`)
	err := repo.Cache(context.Background(), "expires", 200, body, 1*time.Second)
	require.NoError(t, err)

	mr.FastForward(2 * time.Second)

	_, _, found, err := repo.Lookup(context.Background(), "expires")
	require.NoError(t, err)
	assert.False(t, found)
}
