package scaffold

import "fmt"

func genMigration(opts Options) (string, error) {
	table := opts.Names.PluralSnake
	content := fmt.Sprintf(`CREATE TABLE %[1]s (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);

CREATE INDEX idx_%[1]s_created_at_id ON %[1]s (created_at DESC, id DESC);
`, table)
	return content, nil
}

func genSeed(opts Options) (string, error) {
	table := opts.Names.PluralSnake
	seedID := "seed-" + opts.Names.SingularKebab + "-demo"
	name := "Demo " + opts.Names.PascalSingular
	content := fmt.Sprintf(`INSERT INTO %[1]s (id, name, created_at, updated_at)
VALUES (
	'%[2]s',
	'%[3]s',
	'2000-01-01T00:00:00Z',
	'2000-01-01T00:00:00Z'
)
ON CONFLICT(id) DO UPDATE SET
	name = excluded.name,
	created_at = excluded.created_at,
	updated_at = excluded.updated_at;
`, table, seedID, name)
	return content, nil
}
