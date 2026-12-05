package scaffold

import "fmt"

func genService(opts Options) (string, error) {
	n := opts.Names
	raw := fmt.Sprintf(`package service

import (
	"context"
	"crypto/rand"
	"fmt"
	"strings"

	"%[1]s/internal/model"
	"%[1]s/internal/repository"
)

type %[2]sService struct {
	repo repository.%[2]sRepository
}

func New%[2]sService(repo repository.%[2]sRepository) *%[2]sService {
	return &%[2]sService{repo: repo}
}

func (s *%[2]sService) Create(ctx context.Context, input model.Create%[2]sInput) (model.%[2]s, error) {
	normalized, err := normalizeCreate%[2]sInput(input)
	if err != nil {
		return model.%[2]s{}, err
	}
	created, err := s.repo.Create(ctx, normalized)
	if err != nil {
		return model.%[2]s{}, fmt.Errorf("create %[3]s: %%w", err)
	}
	return created, nil
}

func (s *%[2]sService) GetByID(ctx context.Context, id string) (model.%[2]s, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return model.%[2]s{}, model.ErrInvalidInput
	}
	got, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return model.%[2]s{}, fmt.Errorf("get %[3]s: %%w", err)
	}
	return got, nil
}

func (s *%[2]sService) List(ctx context.Context, input model.List%[4]sInput) (model.%[2]sPage, error) {
	if input.PageSize <= 0 {
		input.PageSize = 20
	}
	if input.PageSize > 100 {
		input.PageSize = 100
	}
	page, err := s.repo.List(ctx, input)
	if err != nil {
		return model.%[2]sPage{}, fmt.Errorf("list %[5]s: %%w", err)
	}
	return page, nil
}

func (s *%[2]sService) Delete(ctx context.Context, id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return model.ErrInvalidInput
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete %[3]s: %%w", err)
	}
	return nil
}

func normalizeCreate%[2]sInput(input model.Create%[2]sInput) (model.Create%[2]sInput, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return model.Create%[2]sInput{}, model.ErrInvalidInput
	}
	id := strings.TrimSpace(input.ID)
	if id == "" {
		id = strings.ToLower(rand.Text())
	}
	return model.Create%[2]sInput{ID: id, Name: name}, nil
}
`,
		opts.Module,
		n.PascalSingular,
		n.SingularKebab,
		n.PascalPlural,
		n.PluralKebab,
	)
	return BuildGo(n.SingularSnake+".go", raw)
}
