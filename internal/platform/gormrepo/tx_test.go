package gormrepo

import (
	"context"
	"errors"
	"testing"
	"testing/fstest"
)

func TestTransactorCommitsAndRollsBack(t *testing.T) {
	t.Parallel()

	schemaFS := fstest.MapFS{
		"0001_orgs.sql": &fstest.MapFile{Data: []byte(`
			CREATE TABLE test_orgs (
				id TEXT PRIMARY KEY,
				name TEXT NOT NULL
			);
		`)},
	}

	db := OpenTestDBWithMigrations(t, schemaFS)
	txRunner := NewTransactor(db)
	ctx := context.Background()

	if err := txRunner.WithinTx(ctx, func(txCtx context.Context) error {
		if err := dbFromContext(txCtx, db).Create(&testOrgRecord{ID: "org-1", Name: "One"}).Error; err != nil {
			return err
		}
		return dbFromContext(txCtx, db).Create(&testOrgRecord{ID: "org-2", Name: "Two"}).Error
	}); err != nil {
		t.Fatalf("WithinTx(commit) error = %v", err)
	}

	sentinel := errors.New("abort unit of work")
	err := txRunner.WithinTx(ctx, func(txCtx context.Context) error {
		if createErr := dbFromContext(txCtx, db).Create(&testOrgRecord{ID: "org-3", Name: "RolledBack"}).Error; createErr != nil {
			return createErr
		}
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("WithinTx(rollback) error = %v, want %v", err, sentinel)
	}

	var count int64
	if countErr := dbFromContext(ctx, db).Model(&testOrgRecord{}).Count(&count).Error; countErr != nil {
		t.Fatalf("count orgs: %v", countErr)
	}
	if count != 2 {
		t.Fatalf("org count = %d, want 2 after rollback", count)
	}
}

func TestTransactorSupportsNestedSavepoints(t *testing.T) {
	t.Parallel()

	schemaFS := fstest.MapFS{
		"0001_orgs.sql": &fstest.MapFile{Data: []byte(`
			CREATE TABLE test_orgs (
				id TEXT PRIMARY KEY,
				name TEXT NOT NULL
			);
		`)},
	}

	db := OpenTestDBWithMigrations(t, schemaFS)
	txRunner := NewTransactor(db)
	innerErr := errors.New("inner savepoint failed")

	if err := txRunner.WithinTx(context.Background(), func(outerCtx context.Context) error {
		if createErr := dbFromContext(outerCtx, db).Create(&testOrgRecord{ID: "outer-1", Name: "Outer"}).Error; createErr != nil {
			return createErr
		}
		nestedErr := txRunner.WithinTx(outerCtx, func(innerCtx context.Context) error {
			if createErr := dbFromContext(innerCtx, db).Create(&testOrgRecord{ID: "inner-1", Name: "Inner"}).Error; createErr != nil {
				return createErr
			}
			return innerErr
		})
		if !errors.Is(nestedErr, innerErr) {
			t.Fatalf("nested WithinTx error = %v, want %v", nestedErr, innerErr)
		}
		return nil
	}); err != nil {
		t.Fatalf("outer WithinTx error = %v", err)
	}

	var records []testOrgRecord
	if err := db.Find(&records).Error; err != nil {
		t.Fatalf("find orgs: %v", err)
	}
	if len(records) != 1 || records[0].ID != "outer-1" {
		t.Fatalf("records = %+v, want only outer-1", records)
	}
}

func TestDBFromContextHandlesNilFallback(t *testing.T) {
	t.Parallel()

	if got := dbFromContext(context.Background(), nil); got != nil {
		t.Fatalf("dbFromContext(nil) = %v, want nil", got)
	}
}
