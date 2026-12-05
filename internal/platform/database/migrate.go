package database

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"time"

	"gorm.io/gorm"
)

const createMigrationsTableSQL = `
CREATE TABLE IF NOT EXISTS schema_migrations (
	version TEXT PRIMARY KEY,
	checksum TEXT NOT NULL,
	applied_at TEXT NOT NULL
);`

var ErrMigrationChecksum = errors.New("migration checksum mismatch")

var ErrMigrationMissing = errors.New("applied migration missing")

type migrationFile struct {
	name     string
	body     []byte
	checksum string
}

func Migrate(ctx context.Context, db *gorm.DB, files fs.FS) (int, error) {
	sqlDB, err := db.DB()
	if err != nil {
		return 0, fmt.Errorf("sqlite pool: %w", err)
	}
	if err = ensureMigrationsTable(ctx, sqlDB); err != nil {
		return 0, err
	}
	applied, err := loadAppliedMigrations(ctx, sqlDB)
	if err != nil {
		return 0, err
	}
	planned, err := readMigrationFiles(files)
	if err != nil {
		return 0, err
	}
	if err = verifyApplied(ctx, sqlDB, applied, planned); err != nil {
		return 0, err
	}
	return applyPending(ctx, sqlDB, applied, planned)
}

func ensureMigrationsTable(ctx context.Context, sqlDB *sql.DB) error {
	if _, err := sqlDB.ExecContext(ctx, createMigrationsTableSQL); err != nil {
		return fmt.Errorf("ensure schema_migrations: %w", err)
	}
	return ensureChecksumColumn(ctx, sqlDB)
}

func ensureChecksumColumn(ctx context.Context, sqlDB *sql.DB) error {
	var n int
	err := sqlDB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM pragma_table_info('schema_migrations') WHERE name = 'checksum'`,
	).Scan(&n)
	if err != nil {
		return fmt.Errorf("inspect schema_migrations: %w", err)
	}
	if n > 0 {
		return nil
	}
	_, err = sqlDB.ExecContext(ctx,
		`ALTER TABLE schema_migrations ADD COLUMN checksum TEXT NOT NULL DEFAULT ''`,
	)
	if err != nil {
		return fmt.Errorf("add schema_migrations.checksum: %w", err)
	}
	return nil
}

func loadAppliedMigrations(ctx context.Context, sqlDB *sql.DB) (applied map[string]string, retErr error) {
	rows, err := sqlDB.QueryContext(ctx, `SELECT version, checksum FROM schema_migrations`)
	if err != nil {
		return nil, fmt.Errorf("query schema_migrations: %w", err)
	}
	defer func() {
		if closeErr := rows.Close(); closeErr != nil {
			retErr = errors.Join(retErr, fmt.Errorf("close migration rows: %w", closeErr))
		}
	}()

	applied = make(map[string]string)
	for rows.Next() {
		var version string
		var checksum sql.NullString
		if scanErr := rows.Scan(&version, &checksum); scanErr != nil {
			return nil, fmt.Errorf("scan migration version: %w", scanErr)
		}
		applied[version] = checksum.String
	}
	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, fmt.Errorf("iterate schema_migrations: %w", rowsErr)
	}
	return applied, nil
}

func readMigrationFiles(files fs.FS) ([]migrationFile, error) {
	names, err := fs.Glob(files, "*.sql")
	if err != nil {
		return nil, fmt.Errorf("list migrations: %w", err)
	}
	sort.Strings(names)

	planned := make([]migrationFile, 0, len(names))
	for _, name := range names {
		body, readErr := fs.ReadFile(files, name)
		if readErr != nil {
			return nil, fmt.Errorf("read migration %s: %w", name, readErr)
		}
		planned = append(planned, migrationFile{
			name:     name,
			body:     body,
			checksum: checksumOf(body),
		})
	}
	return planned, nil
}

func verifyApplied(ctx context.Context, sqlDB *sql.DB, applied map[string]string, planned []migrationFile) error {
	byName := make(map[string]migrationFile, len(planned))
	for _, file := range planned {
		byName[file.name] = file
	}

	names := make([]string, 0, len(applied))
	for name := range applied {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		if err := verifyOneApplied(ctx, sqlDB, name, applied[name], byName); err != nil {
			return err
		}
	}
	return nil
}

func verifyOneApplied(ctx context.Context, sqlDB *sql.DB, name, stored string, byName map[string]migrationFile) error {
	file, ok := byName[name]
	if !ok {
		return fmt.Errorf("migration %s is recorded in schema_migrations but missing from the migration set: %w", name, ErrMigrationMissing)
	}
	if stored == "" {
		return stampChecksum(ctx, sqlDB, name, file.checksum)
	}
	if stored != file.checksum {
		return fmt.Errorf("migration %s checksum changed from %s to %s: %w", name, stored, file.checksum, ErrMigrationChecksum)
	}
	return nil
}

func applyPending(ctx context.Context, sqlDB *sql.DB, applied map[string]string, planned []migrationFile) (int, error) {
	count := 0
	for _, file := range planned {
		if _, ok := applied[file.name]; ok {
			continue
		}
		if err := applyMigrationFile(ctx, sqlDB, file); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}

func applyMigrationFile(ctx context.Context, sqlDB *sql.DB, file migrationFile) error {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin migration %s: %w", file.name, err)
	}
	if _, execErr := tx.ExecContext(ctx, string(file.body)); execErr != nil {
		return rollbackWith(tx, fmt.Errorf("exec migration %s: %w", file.name, execErr))
	}

	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, recErr := tx.ExecContext(ctx,
		`INSERT INTO schema_migrations (version, checksum, applied_at) VALUES (?, ?, ?)`,
		file.name, file.checksum, now,
	)
	if recErr != nil {
		return rollbackWith(tx, fmt.Errorf("record migration %s: %w", file.name, recErr))
	}
	if commitErr := tx.Commit(); commitErr != nil {
		return fmt.Errorf("commit migration %s: %w", file.name, commitErr)
	}
	return nil
}

func stampChecksum(ctx context.Context, sqlDB *sql.DB, name, sum string) error {
	res, err := sqlDB.ExecContext(ctx,
		`UPDATE schema_migrations SET checksum = ? WHERE version = ? AND checksum = ''`,
		sum, name,
	)
	if err != nil {
		return fmt.Errorf("stamp checksum for migration %s: %w", name, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("stamp checksum for migration %s: %w", name, err)
	}
	if n != 1 {
		return fmt.Errorf("stamp checksum for migration %s: expected 1 row, updated %d", name, n)
	}
	return nil
}

func checksumOf(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

func rollbackWith(tx *sql.Tx, cause error) error {
	if rbErr := tx.Rollback(); rbErr != nil && !errors.Is(rbErr, sql.ErrTxDone) {
		return errors.Join(cause, fmt.Errorf("rollback: %w", rbErr))
	}
	return cause
}
