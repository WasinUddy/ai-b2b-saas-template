package scaffold

import "fmt"

func genGormRepoTest(opts Options) (string, error) {
	n := opts.Names
	mod := opts.Module
	raw := fmt.Sprintf(`package gormrepo

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"%[1]s/internal/model"
	"%[1]s/internal/platform/database"
)

func Test%[2]sRepoCRUDAndTransactions(t *testing.T) {
	t.Parallel()

	db := OpenTestDB(t)
	repo := New%[2]sRepo(db)
	ctx := context.Background()

	created, err := repo.Create(ctx, model.Create%[2]sInput{ID: "a-1", Name: "Alpha"})
	if err != nil {
		t.Fatalf("Create() error = %%v", err)
	}
	if created.Name != "Alpha" {
		t.Fatalf("Create() name = %%q, want Alpha", created.Name)
	}

	got, err := repo.GetByID(ctx, "a-1")
	if err != nil || got.ID != "a-1" {
		t.Fatalf("GetByID() = (%%+v, %%v), want a-1", got, err)
	}

	abort := errors.New("rollback")
	txErr := NewTransactor(db).WithinTx(ctx, func(txCtx context.Context) error {
		if _, createErr := repo.Create(txCtx, model.Create%[2]sInput{ID: "tx-temp", Name: "Temp"}); createErr != nil {
			return createErr
		}
		return abort
	})
	if !errors.Is(txErr, abort) {
		t.Fatalf("WithinTx() error = %%v, want %%v", txErr, abort)
	}
	if _, getErr := repo.GetByID(ctx, "tx-temp"); !errors.Is(getErr, model.Err%[2]sNotFound) {
		t.Fatalf("GetByID(rolled back) error = %%v, want Err%[2]sNotFound", getErr)
	}

	if err := repo.Delete(ctx, "a-1"); err != nil {
		t.Fatalf("Delete() error = %%v", err)
	}
	if err := repo.Delete(ctx, "a-1"); !errors.Is(err, model.Err%[2]sNotFound) {
		t.Fatalf("Delete() again error = %%v, want Err%[2]sNotFound", err)
	}
}

func Test%[2]sRepoClosedDBErrors(t *testing.T) {
	t.Parallel()

	db := OpenTestDB(t)
	repo := New%[2]sRepo(db)
	ctx := context.Background()

	if err := database.Close(db); err != nil {
		t.Fatalf("Close() error = %%v", err)
	}
	if _, err := repo.Create(ctx, model.Create%[2]sInput{ID: "closed", Name: "Closed"}); err == nil {
		t.Fatal("Create(closed db) = nil, want error")
	}
	if _, err := repo.GetByID(ctx, "a-1"); err == nil {
		t.Fatal("GetByID(closed db) = nil, want error")
	}
	if _, err := repo.List(ctx, model.List%[3]sInput{PageSize: 1}); err == nil {
		t.Fatal("List(closed db) = nil, want error")
	}
	if err := repo.Delete(ctx, "a-1"); err == nil {
		t.Fatal("Delete(closed db) = nil, want error")
	}
}

func Test%[2]sRepoCursorPagination(t *testing.T) {
	t.Parallel()

	db := OpenTestDB(t)
	repo := New%[2]sRepo(db)
	ctx := context.Background()

	for _, in := range []model.Create%[2]sInput{
		{ID: "a-1", Name: "Alpha"},
		{ID: "b-2", Name: "Beta"},
		{ID: "c-3", Name: "Gamma"},
	} {
		if _, err := repo.Create(ctx, in); err != nil {
			t.Fatalf("Create(%%s) error = %%v", in.ID, err)
		}
	}

	all, err := repo.List(ctx, model.List%[3]sInput{PageSize: 0})
	if err != nil || len(all.Items) != 3 || all.NextCursor != "" {
		t.Fatalf("List(default) = (%%#v, %%v), want 3 items and empty cursor", all, err)
	}

	page1, err := repo.List(ctx, model.List%[3]sInput{PageSize: 2})
	if err != nil || len(page1.Items) != 2 || page1.NextCursor == "" {
		t.Fatalf("List(page1) = (%%#v, %%v), want 2 items and cursor", page1, err)
	}

	sortVal, afterID, ok := strings.Cut(page1.NextCursor, "|")
	if !ok {
		t.Fatalf("NextCursor = %%q, missing separator", page1.NextCursor)
	}
	afterAt, err := time.Parse(time.RFC3339Nano, sortVal)
	if err != nil {
		t.Fatalf("Parse(cursor) error = %%v", err)
	}

	page2, err := repo.List(ctx, model.List%[3]sInput{
		PageSize:       2,
		AfterCreatedAt: afterAt,
		AfterID:        afterID,
	})
	if err != nil || len(page2.Items) != 1 || page2.NextCursor != "" {
		t.Fatalf("List(page2) = (%%#v, %%v), want 1 item and empty cursor", page2, err)
	}
}
`, mod, n.PascalSingular, n.PascalPlural)
	return BuildGo(n.SingularSnake+"_test.go", raw)
}
