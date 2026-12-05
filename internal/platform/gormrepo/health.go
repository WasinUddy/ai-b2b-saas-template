package gormrepo

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/wasinuddy/ai-b2b-saas-template/internal/repository"
)

type HealthRepository struct {
	db *gorm.DB
}

func NewHealthRepository(db *gorm.DB) *HealthRepository {
	return &HealthRepository{db: db}
}

func (r *HealthRepository) Ping(ctx context.Context) error {
	sqlDB, err := r.db.DB()
	if err != nil {
		return fmt.Errorf("sqlite pool: %w", err)
	}
	if pingErr := sqlDB.PingContext(ctx); pingErr != nil {
		return fmt.Errorf("ping sqlite: %w", pingErr)
	}
	return nil
}

var _ repository.HealthRepository = (*HealthRepository)(nil)
