package scaffold

import "fmt"

func genModel(opts Options) (string, error) {
	n := opts.Names
	raw := fmt.Sprintf(`package model

import (
	"errors"
	"time"
)

type %[1]s struct {
	ID        string
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type %[1]sPage struct {
	Items      []%[1]s
	NextCursor string
}

type List%[2]sInput struct {
	PageSize       int
	AfterCreatedAt time.Time
	AfterID        string
}

type Create%[1]sInput struct {
	ID   string
	Name string
}

var Err%[1]sNotFound = errors.New("%[3]s not found")
`,
		n.PascalSingular,
		n.PascalPlural,
		n.SingularKebab,
	)
	return BuildGo(n.SingularSnake+".go", raw)
}
