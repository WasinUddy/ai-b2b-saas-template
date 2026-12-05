package scaffold

import "fmt"

func genRepository(opts Options) (string, error) {
	n := opts.Names
	raw := fmt.Sprintf(`package repository

import (
	"context"

	"%[1]s/internal/model"
)

type %[2]sRepository interface {
	Create(ctx context.Context, input model.Create%[2]sInput) (model.%[2]s, error)
	GetByID(ctx context.Context, id string) (model.%[2]s, error)
	List(ctx context.Context, input model.List%[3]sInput) (model.%[2]sPage, error)
	Delete(ctx context.Context, id string) error
}
`,
		opts.Module,
		n.PascalSingular,
		n.PascalPlural,
	)
	return BuildGo(n.SingularSnake+".go", raw)
}
