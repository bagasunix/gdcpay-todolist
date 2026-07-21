package postgresql

import (
	"context"

	"gorm.io/gorm"

	"gdcpay-todolist/internal/domains/repositories"
)

type txContextKey struct{}

func dbFromContext(ctx context.Context, fallback *gorm.DB) *gorm.DB {
	if tx, ok := ctx.Value(txContextKey{}).(*gorm.DB); ok {
		return tx.WithContext(ctx)
	}
	return fallback.WithContext(ctx)
}

type txManager struct {
	db *gorm.DB
}

func (t *txManager) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return t.db.Transaction(func(tx *gorm.DB) error {
		return fn(context.WithValue(ctx, txContextKey{}, tx))
	})
}

func NewTxManager(db *gorm.DB) repositories.TxManager {
	return &txManager{db: db}
}
