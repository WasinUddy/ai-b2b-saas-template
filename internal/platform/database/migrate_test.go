package database_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"path/filepath"
	"testing"
	"testing/fstest"

	"gorm.io/gorm"

	"github.com/wasinuddy/ai-b2b-saas-template/internal/platform/config"
	"github.com/wasinuddy/ai-b2b-saas-template/internal/platform/database"
	"github.com/wasinuddy/ai-b2b-saas-template/migrations"
)

func TestMigrateEmbeddedStartsClean(t *testing.T) {
	t.Parallel()

	dsn := "file:" + filepath.Join(t.TempDir(), "embedded.db") + "?_pragma=foreign_keys(1)"
	db, err := database.Open(config.Config{DBDSN: dsn})
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() {
		if closeErr := database.Close(db); closeErr != nil {
			t.Errorf("Close() error = %v", closeErr)
		}
	})

	if _, migErr := database.Migrate(context.Background(), db, migrations.Files); migErr != nil {
		t.Fatalf("Migrate(migrations.Files) error = %v", migErr)
	}
}

func TestMigrateIsOrderedAndIdempotent(t *testing.T) {
	t.Parallel()

	dsn := "file:" + filepath.Join(t.TempDir(), "test.db") + "?_pragma=foreign_keys(1)"
	db, err := database.Open(config.Config{DBDSN: dsn})
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() {
		if closeErr := database.Close(db); closeErr != nil {
			t.Errorf("Close() error = %v", closeErr)
		}
	})

	fsys := fstest.MapFS{
		"0001_create_items.sql": &fstest.MapFile{Data: []byte(`CREATE TABLE items (id TEXT PRIMARY KEY);`)},
		"0002_add_name.sql":     &fstest.MapFile{Data: []byte(`ALTER TABLE items ADD COLUMN name TEXT NOT NULL DEFAULT '';`)},
	}

	ctx := context.Background()
	applied, err := database.Migrate(ctx, db, fsys)
	if err != nil {
		t.Fatalf("first Migrate() error = %v", err)
	}
	if applied != 2 {
		t.Fatalf("applied = %d, want 2", applied)
	}

	appliedAgain, err := database.Migrate(ctx, db, fsys)
	if err != nil {
		t.Fatalf("second Migrate() error = %v", err)
	}
	if appliedAgain != 0 {
		t.Fatalf("expected 0 migrations on second run, got %d", appliedAgain)
	}
}

func TestMigrateRollsBackBrokenSQL(t *testing.T) {
	t.Parallel()

	dsn := "file:" + filepath.Join(t.TempDir(), "broken.db") + "?_pragma=foreign_keys(1)"
	db, err := database.Open(config.Config{DBDSN: dsn})
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() {
		if closeErr := database.Close(db); closeErr != nil {
			t.Errorf("Close() error = %v", closeErr)
		}
	})

	fsys := fstest.MapFS{
		"0001_good.sql": &fstest.MapFile{Data: []byte(`CREATE TABLE items (id TEXT PRIMARY KEY);`)},
		"0002_bad.sql":  &fstest.MapFile{Data: []byte(`CREATE TABLE broken (id TEXT); INVALID SQL;`)},
	}

	applied, err := database.Migrate(context.Background(), db, fsys)
	if err == nil {
		t.Fatal("expected error for broken SQL migration, got nil")
	}
	if applied != 1 {
		t.Fatalf("applied = %d, want 1", applied)
	}
}

func TestMigrateStoresAndRejectsChecksumChanges(t *testing.T) {
	t.Parallel()

	db := openTestDB(t)
	original := []byte(`CREATE TABLE items (id TEXT PRIMARY KEY);`)
	fsys := fstest.MapFS{
		"0001_create_items.sql": &fstest.MapFile{Data: append([]byte(nil), original...)},
	}

	ctx := context.Background()
	applied, err := database.Migrate(ctx, db, fsys)
	if err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}
	if applied != 1 {
		t.Fatalf("applied = %d, want 1", applied)
	}
	if got := migrationChecksum(t, db, "0001_create_items.sql"); got != sha256Hex(original) {
		t.Fatalf("checksum = %s, want %s", got, sha256Hex(original))
	}

	fsys["0001_create_items.sql"].Data = []byte(`CREATE TABLE items (id TEXT PRIMARY KEY, extra TEXT);`)
	fsys["0002_extra.sql"] = &fstest.MapFile{Data: []byte(`CREATE TABLE extra (id TEXT PRIMARY KEY);`)}
	_, err = database.Migrate(ctx, db, fsys)
	if !errors.Is(err, database.ErrMigrationChecksum) {
		t.Fatalf("Migrate() error = %v, want ErrMigrationChecksum", err)
	}
	if cols := itemsColumnCount(t, db); cols != 1 {
		t.Fatalf("items columns = %d, want 1", cols)
	}
	if tableExists(t, db, "extra") {
		t.Fatal("extra table was created after a checksum mismatch")
	}
}

func TestMigrateRejectsMissingAppliedFile(t *testing.T) {
	t.Parallel()

	db := openTestDB(t)
	body := []byte(`CREATE TABLE items (id TEXT PRIMARY KEY);`)
	fsys := fstest.MapFS{
		"0001_create_items.sql": &fstest.MapFile{Data: body},
	}
	ctx := context.Background()
	if _, err := database.Migrate(ctx, db, fsys); err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}

	_, err := database.Migrate(ctx, db, fstest.MapFS{})
	if !errors.Is(err, database.ErrMigrationMissing) {
		t.Fatalf("Migrate() error = %v, want ErrMigrationMissing", err)
	}
}

func TestMigrateBackfillsLegacyChecksum(t *testing.T) {
	t.Parallel()

	db := openTestDB(t)
	sqlDB := testSQL(t, db)
	body := []byte(`CREATE TABLE items (id TEXT PRIMARY KEY);`)
	if _, err := sqlDB.Exec(`CREATE TABLE schema_migrations (version TEXT PRIMARY KEY, applied_at TEXT NOT NULL)`); err != nil {
		t.Fatalf("create legacy schema_migrations: %v", err)
	}
	if _, err := sqlDB.Exec(`CREATE TABLE items (id TEXT PRIMARY KEY)`); err != nil {
		t.Fatalf("create items: %v", err)
	}
	if _, err := sqlDB.Exec(
		`INSERT INTO schema_migrations (version, applied_at) VALUES (?, ?)`,
		"0001_create_items.sql", "2020-01-01T00:00:00Z",
	); err != nil {
		t.Fatalf("insert legacy migration: %v", err)
	}

	fsys := fstest.MapFS{
		"0001_create_items.sql": &fstest.MapFile{Data: body},
	}
	applied, err := database.Migrate(context.Background(), db, fsys)
	if err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}
	if applied != 0 {
		t.Fatalf("applied = %d, want 0", applied)
	}
	if got := migrationChecksum(t, db, "0001_create_items.sql"); got != sha256Hex(body) {
		t.Fatalf("checksum = %s, want %s", got, sha256Hex(body))
	}
}

func openTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	dsn := "file:" + filepath.Join(t.TempDir(), "test.db") + "?_pragma=foreign_keys(1)"
	db, err := database.Open(config.Config{DBDSN: dsn})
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

func testSQL(t *testing.T, db *gorm.DB) *sql.DB {
	t.Helper()

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("DB() error = %v", err)
	}
	return sqlDB
}

func migrationChecksum(t *testing.T, db *gorm.DB, version string) string {
	t.Helper()

	var sum string
	err := testSQL(t, db).QueryRow(
		`SELECT checksum FROM schema_migrations WHERE version = ?`, version,
	).Scan(&sum)
	if err != nil {
		t.Fatalf("checksum %s: %v", version, err)
	}
	return sum
}

func tableExists(t *testing.T, db *gorm.DB, name string) bool {
	t.Helper()

	var n int
	err := testSQL(t, db).QueryRow(
		`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, name,
	).Scan(&n)
	if err != nil {
		t.Fatalf("table %s: %v", name, err)
	}
	return n == 1
}

func itemsColumnCount(t *testing.T, db *gorm.DB) int {
	t.Helper()

	var n int
	err := testSQL(t, db).QueryRow(`SELECT COUNT(*) FROM pragma_table_info('items')`).Scan(&n)
	if err != nil {
		t.Fatalf("items columns: %v", err)
	}
	return n
}

func sha256Hex(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}
