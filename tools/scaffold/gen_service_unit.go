package scaffold

import "fmt"

func genServiceTest(opts Options) (string, error) {
	n := opts.Names
	mod := opts.Module
	raw := fmt.Sprintf(`package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"%[1]s/internal/model"
)

type fake%[2]sRepo struct {
	byID       map[string]model.%[2]s
	order      []string
	err        error
	lastListIn model.List%[3]sInput
}

func (f *fake%[2]sRepo) Create(_ context.Context, input model.Create%[2]sInput) (model.%[2]s, error) {
	if f.err != nil {
		return model.%[2]s{}, f.err
	}
	if f.byID == nil {
		f.byID = map[string]model.%[2]s{}
	}
	now := time.Now().UTC()
	item := model.%[2]s{ID: input.ID, Name: input.Name, CreatedAt: now, UpdatedAt: now}
	f.byID[item.ID] = item
	f.order = append(f.order, item.ID)
	return item, nil
}

func (f *fake%[2]sRepo) GetByID(_ context.Context, id string) (model.%[2]s, error) {
	if f.err != nil {
		return model.%[2]s{}, f.err
	}
	item, ok := f.byID[id]
	if !ok {
		return model.%[2]s{}, model.Err%[2]sNotFound
	}
	return item, nil
}

func (f *fake%[2]sRepo) List(_ context.Context, input model.List%[3]sInput) (model.%[2]sPage, error) {
	f.lastListIn = input
	if f.err != nil {
		return model.%[2]sPage{}, f.err
	}
	limit := input.PageSize
	items := make([]model.%[2]s, 0, limit)
	for _, id := range f.order {
		items = append(items, f.byID[id])
		if len(items) >= limit {
			break
		}
	}
	return model.%[2]sPage{Items: items}, nil
}

func (f *fake%[2]sRepo) Delete(_ context.Context, id string) error {
	if f.err != nil {
		return f.err
	}
	if _, ok := f.byID[id]; !ok {
		return model.Err%[2]sNotFound
	}
	delete(f.byID, id)
	return nil
}

func Test%[2]sServiceCreateAndGetByID(t *testing.T) {
	t.Parallel()

	repo := &fake%[2]sRepo{}
	svc := New%[2]sService(repo)
	ctx := context.Background()

	got, err := svc.Create(ctx, model.Create%[2]sInput{Name: "  Alpha  "})
	if err != nil {
		t.Fatalf("Create() error = %%v", err)
	}
	if got.Name != "Alpha" || got.ID == "" {
		t.Fatalf("Create() = %%+v, want trimmed Alpha and generated ID", got)
	}

	explicit, err := svc.Create(ctx, model.Create%[2]sInput{ID: "  custom-1  ", Name: "Beta"})
	if err != nil {
		t.Fatalf("Create(explicit) error = %%v", err)
	}
	if explicit.ID != "custom-1" {
		t.Fatalf("Create(explicit) ID = %%q, want custom-1", explicit.ID)
	}

	fetched, err := svc.GetByID(ctx, "  custom-1  ")
	if err != nil {
		t.Fatalf("GetByID() error = %%v", err)
	}
	if fetched.Name != "Beta" {
		t.Fatalf("GetByID() name = %%q, want Beta", fetched.Name)
	}

	if _, err := svc.Create(ctx, model.Create%[2]sInput{Name: "  "}); !errors.Is(err, model.ErrInvalidInput) {
		t.Fatalf("Create(blank) error = %%v, want ErrInvalidInput", err)
	}
	if _, err := svc.GetByID(ctx, "   "); !errors.Is(err, model.ErrInvalidInput) {
		t.Fatalf("GetByID(blank) error = %%v, want ErrInvalidInput", err)
	}
	if _, err := svc.GetByID(ctx, "missing"); !errors.Is(err, model.Err%[2]sNotFound) {
		t.Fatalf("GetByID(missing) error = %%v, want Err%[2]sNotFound", err)
	}
}

func Test%[2]sServiceListClampsPageSizeAndDelete(t *testing.T) {
	t.Parallel()

	repo := &fake%[2]sRepo{}
	svc := New%[2]sService(repo)
	ctx := context.Background()

	created, err := svc.Create(ctx, model.Create%[2]sInput{ID: "item-1", Name: "One"})
	if err != nil {
		t.Fatalf("Create() error = %%v", err)
	}

	cases := []struct {
		in   int
		want int
	}{
		{in: -1, want: 20},
		{in: 0, want: 20},
		{in: 1, want: 1},
		{in: 100, want: 100},
		{in: 101, want: 100},
	}
	for _, tc := range cases {
		page, listErr := svc.List(ctx, model.List%[3]sInput{PageSize: tc.in})
		if listErr != nil {
			t.Fatalf("List(%%d) error = %%v", tc.in, listErr)
		}
		if repo.lastListIn.PageSize != tc.want || len(page.Items) != 1 {
			t.Fatalf("List(%%d) clamped=%%d items=%%d, want %%d and 1", tc.in, repo.lastListIn.PageSize, len(page.Items), tc.want)
		}
	}

	if err := svc.Delete(ctx, "   "); !errors.Is(err, model.ErrInvalidInput) {
		t.Fatalf("Delete(blank) error = %%v, want ErrInvalidInput", err)
	}
	if err := svc.Delete(ctx, "  "+created.ID+"  "); err != nil {
		t.Fatalf("Delete() error = %%v", err)
	}
	if err := svc.Delete(ctx, created.ID); !errors.Is(err, model.Err%[2]sNotFound) {
		t.Fatalf("Delete(again) error = %%v, want Err%[2]sNotFound", err)
	}
}

func Test%[2]sServicePropagatesRepositoryErrors(t *testing.T) {
	t.Parallel()

	boom := errors.New("db unavailable")
	svc := New%[2]sService(&fake%[2]sRepo{err: boom})
	ctx := context.Background()

	if _, err := svc.Create(ctx, model.Create%[2]sInput{Name: "Alpha"}); !errors.Is(err, boom) {
		t.Fatalf("Create(err) = %%v, want boom", err)
	}
	if _, err := svc.GetByID(ctx, "id-1"); !errors.Is(err, boom) {
		t.Fatalf("GetByID(err) = %%v, want boom", err)
	}
	if _, err := svc.List(ctx, model.List%[3]sInput{PageSize: 10}); !errors.Is(err, boom) {
		t.Fatalf("List(err) = %%v, want boom", err)
	}
	if err := svc.Delete(ctx, "id-1"); !errors.Is(err, boom) {
		t.Fatalf("Delete(err) = %%v, want boom", err)
	}
}
`, mod, n.PascalSingular, n.PascalPlural)
	return BuildGo(n.SingularSnake+"_test.go", raw)
}
