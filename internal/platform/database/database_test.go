package database_test

import (
	"fmt"
	"path/filepath"
	"sync"
	"testing"

	"gorm.io/gorm"

	"github.com/wasinuddy/ai-b2b-saas-template/internal/platform/config"
	"github.com/wasinuddy/ai-b2b-saas-template/internal/platform/database"
)

func TestOpenAppliesPragmasAndSerializesConcurrentWrites(t *testing.T) {
	t.Parallel()

	db := openTempWALDB(t)
	assertForeignKeysEnabled(t, db)

	if err := db.Exec("CREATE TABLE counter_events (id INTEGER PRIMARY KEY, label TEXT NOT NULL)").Error; err != nil {
		t.Fatalf("create table: %v", err)
	}

	const workers = 20
	runConcurrentCounterWrites(t, db, workers)

	var total int64
	if err := db.Raw("SELECT COUNT(*) FROM counter_events").Scan(&total).Error; err != nil {
		t.Fatalf("count rows: %v", err)
	}
	if total != workers {
		t.Fatalf("row count = %d, want %d", total, workers)
	}
}

func openTempWALDB(t *testing.T) *gorm.DB {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "concurrent.db")
	db, err := database.Open(config.Config{
		DBDSN: fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)", dbPath),
	})
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() {
		if closeErr := database.Close(db); closeErr != nil {
			t.Errorf("Close() error = %v", closeErr)
		}
	})
	return db
}

func assertForeignKeysEnabled(t *testing.T, db *gorm.DB) {
	t.Helper()
	var fkEnabled int
	if err := db.Raw("PRAGMA foreign_keys").Scan(&fkEnabled).Error; err != nil {
		t.Fatalf("PRAGMA foreign_keys: %v", err)
	}
	if fkEnabled != 1 {
		t.Fatalf("foreign_keys = %d, want 1", fkEnabled)
	}
}

func runConcurrentCounterWrites(t *testing.T, db *gorm.DB, workers int) {
	t.Helper()
	errCh := make(chan error, workers)
	var wg sync.WaitGroup
	for i := range workers {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			if err := insertCounterEvent(db, id); err != nil {
				errCh <- err
			}
		}(i)
	}
	wg.Wait()
	close(errCh)
	for txErr := range errCh {
		t.Fatalf("concurrent write failed (SQLITE_BUSY regression): %v", txErr)
	}
}

func insertCounterEvent(db *gorm.DB, id int) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var current int64
		if err := tx.Raw("SELECT COUNT(*) FROM counter_events").Scan(&current).Error; err != nil {
			return err
		}
		return tx.Exec(
			"INSERT INTO counter_events (id, label) VALUES (?, ?)",
			id+1,
			fmt.Sprintf("w-%d-%d", id, current),
		).Error
	})
}
