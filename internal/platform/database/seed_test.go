package database_test

import (
	"context"
	"strings"
	"testing"
	"testing/fstest"

	"gorm.io/gorm"

	"github.com/wasinuddy/ai-b2b-saas-template/internal/platform/database"
	"github.com/wasinuddy/ai-b2b-saas-template/migrations"
	"github.com/wasinuddy/ai-b2b-saas-template/seeds"
)

const demoSeed = `
CREATE TABLE IF NOT EXISTS demo_items (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL
);
INSERT INTO demo_items (id, name) VALUES ('item-1', 'alpha')
ON CONFLICT(id) DO UPDATE SET name = excluded.name;
`

func TestSeedIsDeterministic(t *testing.T) {
	t.Parallel()

	db := openTestDB(t)
	fsys := fstest.MapFS{
		"0001_items.sql": &fstest.MapFile{Data: []byte(demoSeed)},
	}
	ctx := context.Background()

	first, err := database.Seed(ctx, db, fsys)
	if err != nil {
		t.Fatalf("Seed() error = %v", err)
	}
	if first != 1 {
		t.Fatalf("seeded = %d, want 1", first)
	}
	second, err := database.Seed(ctx, db, fsys)
	if err != nil {
		t.Fatalf("second Seed() error = %v", err)
	}
	if second != 1 {
		t.Fatalf("second seeded = %d, want 1", second)
	}
	if got := demoItemName(t, db); got != "alpha" {
		t.Fatalf("name = %q, want alpha", got)
	}
	if count := demoItemCount(t, db); count != 1 {
		t.Fatalf("rows = %d, want 1", count)
	}

	updated := strings.ReplaceAll(demoSeed, "'alpha'", "'beta'")
	fsys["0001_items.sql"].Data = []byte(updated)
	if _, err := database.Seed(ctx, db, fsys); err != nil {
		t.Fatalf("updated Seed() error = %v", err)
	}
	if got := demoItemName(t, db); got != "beta" {
		t.Fatalf("name = %q, want beta", got)
	}
	if count := demoItemCount(t, db); count != 1 {
		t.Fatalf("rows = %d, want 1", count)
	}
	if tableExists(t, db, "schema_migrations") {
		t.Fatal("seed recorded a schema_migrations row")
	}
}

func TestSeedRollsBackBrokenFile(t *testing.T) {
	t.Parallel()

	db := openTestDB(t)
	fsys := fstest.MapFS{
		"0001_items.sql": &fstest.MapFile{Data: []byte(demoSeed)},
		"0002_bad.sql":   &fstest.MapFile{Data: []byte("CREATE TABLE extra (id TEXT PRIMARY KEY); NOT VALID SQL;")},
	}

	seeded, err := database.Seed(context.Background(), db, fsys)
	if err == nil {
		t.Fatal("expected broken seed to fail")
	}
	if seeded != 1 {
		t.Fatalf("seeded = %d, want 1", seeded)
	}
	if !tableExists(t, db, "demo_items") {
		t.Fatal("demo_items was rolled back with the later file")
	}
	if tableExists(t, db, "extra") {
		t.Fatal("extra table survived a failed seed file")
	}
}

func TestSeedEmbeddedFilesAreIdempotent(t *testing.T) {
	t.Parallel()

	db := openTestDB(t)
	ctx := context.Background()
	if _, err := database.Migrate(ctx, db, migrations.Files); err != nil {
		t.Fatalf("Migrate(migrations.Files) error = %v", err)
	}
	first, err := database.Seed(ctx, db, seeds.Files)
	if err != nil {
		t.Fatalf("Seed(seeds.Files) error = %v", err)
	}
	second, err := database.Seed(ctx, db, seeds.Files)
	if err != nil {
		t.Fatalf("second Seed(seeds.Files) error = %v", err)
	}
	if first != second {
		t.Fatalf("seed files = %d then %d", first, second)
	}
}

func demoItemName(t *testing.T, db *gorm.DB) string {
	t.Helper()

	var name string
	err := testSQL(t, db).QueryRow(`SELECT name FROM demo_items WHERE id = ?`, "item-1").Scan(&name)
	if err != nil {
		t.Fatalf("demo item name: %v", err)
	}
	return name
}

func demoItemCount(t *testing.T, db *gorm.DB) int {
	t.Helper()

	var n int
	if err := testSQL(t, db).QueryRow(`SELECT COUNT(*) FROM demo_items`).Scan(&n); err != nil {
		t.Fatalf("demo item count: %v", err)
	}
	return n
}
