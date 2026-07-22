package postgresql

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"gdcpay-todolist/internal/domains/repositories"
)

func setupTxManager(t *testing.T) (repositories.TxManager, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: db}), &gorm.Config{})
	require.NoError(t, err)
	return NewTxManager(gormDB), mock
}

func TestTxManager_WithinTransaction_Success(t *testing.T) {
	mgr, mock := setupTxManager(t)

	mock.ExpectBegin()
	mock.ExpectCommit()

	called := false
	err := mgr.WithinTransaction(context.Background(), func(ctx context.Context) error {
		called = true
		return nil
	})

	require.NoError(t, err)
	assert.True(t, called)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestTxManager_WithinTransaction_RollbackOnError(t *testing.T) {
	mgr, mock := setupTxManager(t)

	mock.ExpectBegin()
	mock.ExpectRollback()

	expectedErr := errors.New("something failed")
	err := mgr.WithinTransaction(context.Background(), func(ctx context.Context) error {
		return expectedErr
	})

	require.Error(t, err)
	assert.Equal(t, expectedErr, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestTxManager_WithinTransaction_ContextHasTx(t *testing.T) {
	mgr, mock := setupTxManager(t)

	mock.ExpectBegin()
	mock.ExpectCommit()

	var ctxDB *gorm.DB
	err := mgr.WithinTransaction(context.Background(), func(ctx context.Context) error {
		raw := ctx.Value(txContextKey{})
		if raw == nil {
			return errors.New("tx not in context")
		}
		var ok bool
		ctxDB, ok = raw.(*gorm.DB)
		if !ok {
			return errors.New("context value is not *gorm.DB")
		}
		return nil
	})

	require.NoError(t, err)
	assert.NotNil(t, ctxDB)
	assert.NoError(t, mock.ExpectationsWereMet())
}
