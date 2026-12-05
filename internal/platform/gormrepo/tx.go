package gormrepo

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/wasinuddy/ai-b2b-saas-template/internal/repository"
)

type txContextKey struct{}

func bindContext(ctx context.Context, conn *gorm.DB) *gorm.DB {
	if conn == nil || conn.Statement == nil {
		return conn
	}
	return conn.WithContext(ctx)
}

func dbFromContext(ctx context.Context, fallback *gorm.DB) *gorm.DB {
	if tx, ok := ctx.Value(txContextKey{}).(*gorm.DB); ok && tx != nil {
		return bindContext(ctx, tx)
	}
	return bindContext(ctx, fallback)
}

type Transactor struct {
	db *gorm.DB
}

func NewTransactor(db *gorm.DB) *Transactor {
	return &Transactor{db: db}
}

func (t *Transactor) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	conn := dbFromContext(ctx, t.db)
	if err := conn.Transaction(func(tx *gorm.DB) error {
		txCtx := context.WithValue(ctx, txContextKey{}, tx)
		return fn(txCtx)
	}); err != nil {
		return fmt.Errorf("within transaction: %w", err)
	}
	return nil
}

var _ repository.Transactor = (*Transactor)(nil)
