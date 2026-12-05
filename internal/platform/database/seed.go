package database

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"sort"

	"gorm.io/gorm"
)

func Seed(ctx context.Context, db *gorm.DB, files fs.FS) (int, error) {
	sqlDB, err := db.DB()
	if err != nil {
		return 0, fmt.Errorf("sqlite pool: %w", err)
	}
	names, err := fs.Glob(files, "*.sql")
	if err != nil {
		return 0, fmt.Errorf("list seeds: %w", err)
	}
	sort.Strings(names)

	count := 0
	for _, name := range names {
		if execErr := execSeedFile(ctx, sqlDB, files, name); execErr != nil {
			return count, execErr
		}
		count++
	}
	return count, nil
}

func execSeedFile(ctx context.Context, sqlDB *sql.DB, files fs.FS, name string) error {
	body, err := fs.ReadFile(files, name)
	if err != nil {
		return fmt.Errorf("read seed %s: %w", name, err)
	}
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin seed %s: %w", name, err)
	}
	if _, execErr := tx.ExecContext(ctx, string(body)); execErr != nil {
		return rollbackWith(tx, fmt.Errorf("exec seed %s: %w", name, execErr))
	}
	if commitErr := tx.Commit(); commitErr != nil {
		return fmt.Errorf("commit seed %s: %w", name, commitErr)
	}
	return nil
}
