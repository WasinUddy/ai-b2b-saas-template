package gormrepo

import (
	"fmt"
	"io/fs"
	"sync/atomic"
	"testing"
	"testing/fstest"

	"gorm.io/gorm"

	"github.com/wasinuddy/ai-b2b-saas-template/internal/platform/config"
	"github.com/wasinuddy/ai-b2b-saas-template/internal/platform/database"
	"github.com/wasinuddy/ai-b2b-saas-template/migrations"
)

var testDBSeq atomic.Uint64

func OpenTestDB(tb testing.TB) *gorm.DB {
	tb.Helper()
	return OpenTestDBWithMigrations(tb, migrations.Files)
}

func OpenTestDBWithMigrations(tb testing.TB, files fs.FS) *gorm.DB {
	tb.Helper()

	dsn := fmt.Sprintf(
		"file:gormrepo_test_%d?mode=memory&cache=shared&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)",
		testDBSeq.Add(1),
	)
	db, err := database.Open(config.Config{DBDSN: dsn})
	if err != nil {
		tb.Fatalf("database.Open() error = %v", err)
	}
	tb.Cleanup(func() {
		if closeErr := database.Close(db); closeErr != nil {
			tb.Errorf("database.Close() error = %v", closeErr)
		}
	})

	if files != nil {
		if _, migErr := database.Migrate(tb.Context(), db, files); migErr != nil {
			tb.Fatalf("database.Migrate() error = %v", migErr)
		}
	}
	return db
}

type testOrgRecord struct {
	ID   string `gorm:"primaryKey;column:id"`
	Name string `gorm:"column:name"`
}

func (testOrgRecord) TableName() string { return "test_orgs" }

type testMemberRecord struct {
	ID    string `gorm:"primaryKey;column:id"`
	OrgID string `gorm:"column:org_id"`
}

func (testMemberRecord) TableName() string { return "test_members" }

func TestOpenTestDBAppliesMigrationsAndForeignKeys(t *testing.T) {
	t.Parallel()

	schemaFS := fstest.MapFS{
		"0001_orgs.sql": &fstest.MapFile{Data: []byte(`
			CREATE TABLE test_orgs (
				id TEXT PRIMARY KEY,
				name TEXT NOT NULL
			);
		`)},
		"0002_members.sql": &fstest.MapFile{Data: []byte(`
			CREATE TABLE test_members (
				id TEXT PRIMARY KEY,
				org_id TEXT NOT NULL REFERENCES test_orgs(id) ON DELETE CASCADE
			);
		`)},
	}

	db := OpenTestDBWithMigrations(t, schemaFS)

	if err := db.Create(&testOrgRecord{ID: "org-1", Name: "Acme"}).Error; err != nil {
		t.Fatalf("insert org: %v", err)
	}
	if err := db.Create(&testMemberRecord{ID: "mem-1", OrgID: "org-1"}).Error; err != nil {
		t.Fatalf("insert valid member: %v", err)
	}
	if err := db.Create(&testMemberRecord{ID: "mem-orphan", OrgID: "missing-org"}).Error; err == nil {
		t.Fatal("expected foreign key violation for missing org_id, got nil")
	}
}

func TestOpenTestDBIsolatesInstances(t *testing.T) {
	t.Parallel()

	schemaFS := fstest.MapFS{
		"0001_orgs.sql": &fstest.MapFile{Data: []byte(`
			CREATE TABLE test_orgs (
				id TEXT PRIMARY KEY,
				name TEXT NOT NULL
			);
		`)},
	}

	dbA := OpenTestDBWithMigrations(t, schemaFS)
	dbB := OpenTestDBWithMigrations(t, schemaFS)

	if err := dbA.Create(&testOrgRecord{ID: "org-only-a", Name: "Alpha"}).Error; err != nil {
		t.Fatalf("insert into dbA: %v", err)
	}

	var count int64
	if err := dbB.Model(&testOrgRecord{}).Count(&count).Error; err != nil {
		t.Fatalf("count in dbB: %v", err)
	}
	if count != 0 {
		t.Fatalf("dbB row count = %d, want 0 (isolated from dbA)", count)
	}
}
