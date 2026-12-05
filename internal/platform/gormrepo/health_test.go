package gormrepo_test

import (
	"context"
	"testing"

	"gorm.io/gorm"

	"github.com/wasinuddy/ai-b2b-saas-template/internal/platform/database"
	"github.com/wasinuddy/ai-b2b-saas-template/internal/platform/gormrepo"
)

func TestHealthRepositoryPing(t *testing.T) {
	t.Parallel()

	db := gormrepo.OpenTestDB(t)
	repo := gormrepo.NewHealthRepository(db)

	if err := repo.Ping(context.Background()); err != nil {
		t.Fatalf("Ping() error = %v", err)
	}
}

func TestHealthRepositoryPingClosedDatabase(t *testing.T) {
	t.Parallel()

	db := gormrepo.OpenTestDB(t)
	if err := database.Close(db); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	repo := gormrepo.NewHealthRepository(db)
	if err := repo.Ping(context.Background()); err == nil {
		t.Fatal("Ping() on closed database = nil, want error")
	}
}

func TestHealthRepositoryPingInvalidPool(t *testing.T) {
	t.Parallel()

	repo := gormrepo.NewHealthRepository(&gorm.DB{Config: &gorm.Config{}})
	if err := repo.Ping(context.Background()); err == nil {
		t.Fatal("Ping() on uninitialized gorm.DB = nil, want error")
	}
}
