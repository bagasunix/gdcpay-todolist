package cache

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gdcpay-todolist/internal/domains/repositories"
)

func setupSessionRepo(t *testing.T) (repositories.SessionRepository, *miniredis.Miniredis) {
	t.Helper()
	mr := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	return NewSessionRepository(client), mr
}

func TestSessionRepository_Save(t *testing.T) {
	repo, _ := setupSessionRepo(t)

	err := repo.Save(context.Background(), "sess-1", "user-42", 1*time.Hour)
	require.NoError(t, err)
}

func TestSessionRepository_Exists_Yes(t *testing.T) {
	repo, _ := setupSessionRepo(t)

	err := repo.Save(context.Background(), "sess-1", "user-42", 1*time.Hour)
	require.NoError(t, err)

	exists, err := repo.Exists(context.Background(), "sess-1")
	require.NoError(t, err)
	assert.True(t, exists)
}

func TestSessionRepository_Exists_No(t *testing.T) {
	repo, _ := setupSessionRepo(t)

	exists, err := repo.Exists(context.Background(), "nonexistent")
	require.NoError(t, err)
	assert.False(t, exists)
}

func TestSessionRepository_Delete(t *testing.T) {
	repo, _ := setupSessionRepo(t)

	err := repo.Save(context.Background(), "sess-1", "user-42", 1*time.Hour)
	require.NoError(t, err)

	err = repo.Delete(context.Background(), "sess-1")
	require.NoError(t, err)

	exists, err := repo.Exists(context.Background(), "sess-1")
	require.NoError(t, err)
	assert.False(t, exists)
}

func TestSessionRepository_Delete_NonExistent(t *testing.T) {
	repo, _ := setupSessionRepo(t)

	err := repo.Delete(context.Background(), "nonexistent")
	require.NoError(t, err)
}

func TestSessionRepository_Save_Overwrite(t *testing.T) {
	repo, _ := setupSessionRepo(t)

	err := repo.Save(context.Background(), "sess-1", "user-1", 1*time.Hour)
	require.NoError(t, err)

	err = repo.Save(context.Background(), "sess-1", "user-2", 1*time.Hour)
	require.NoError(t, err)

	exists, err := repo.Exists(context.Background(), "sess-1")
	require.NoError(t, err)
	assert.True(t, exists)
}

func TestSessionRepository_Exists_AfterExpiry(t *testing.T) {
	repo, mr := setupSessionRepo(t)

	err := repo.Save(context.Background(), "sess-1", "user-42", 1*time.Second)
	require.NoError(t, err)

	mr.FastForward(2 * time.Second)

	exists, err := repo.Exists(context.Background(), "sess-1")
	require.NoError(t, err)
	assert.False(t, exists)
}

func TestSessionRepository_FullLifecycle(t *testing.T) {
	repo, _ := setupSessionRepo(t)

	err := repo.Save(context.Background(), "session-abc", "user-99", 30*time.Minute)
	require.NoError(t, err)

	exists, err := repo.Exists(context.Background(), "session-abc")
	require.NoError(t, err)
	assert.True(t, exists)

	err = repo.Delete(context.Background(), "session-abc")
	require.NoError(t, err)

	exists, err = repo.Exists(context.Background(), "session-abc")
	require.NoError(t, err)
	assert.False(t, exists)
}
