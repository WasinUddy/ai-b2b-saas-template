package scaffold

import (
	"fmt"
	"path/filepath"
)

type fileSpec struct {
	path string
	gen  func(Options) (string, error)
}

func Plan(opts Options) ([]PlannedFile, error) {
	migPrefix, err := NextSQLPrefix(filepath.Join(opts.Root, "migrations"))
	if err != nil {
		return nil, err
	}
	seedPrefix, err := NextSQLPrefix(filepath.Join(opts.Root, "seeds"))
	if err != nil {
		return nil, err
	}

	specs := []fileSpec{
		{filepath.Join(opts.Root, "migrations", fmt.Sprintf("%s_create_%s.sql", migPrefix, opts.Names.PluralSnake)), genMigration},
		{filepath.Join(opts.Root, "seeds", fmt.Sprintf("%s_%s.sql", seedPrefix, opts.Names.PluralSnake)), genSeed},
		{filepath.Join(opts.Root, "internal/model", opts.Names.SingularSnake+".go"), genModel},
		{filepath.Join(opts.Root, "internal/repository", opts.Names.SingularSnake+".go"), genRepository},
		{filepath.Join(opts.Root, "internal/platform/gormrepo", opts.Names.SingularSnake+".go"), genGormRepo},
		{filepath.Join(opts.Root, "internal/platform/gormrepo", opts.Names.SingularSnake+"_test.go"), genGormRepoTest},
		{filepath.Join(opts.Root, "internal/service", opts.Names.SingularSnake+".go"), genService},
		{filepath.Join(opts.Root, "internal/service", opts.Names.SingularSnake+"_test.go"), genServiceTest},
		{filepath.Join(opts.Root, "internal/handler", opts.Names.SingularSnake+".go"), genHandler},
		{filepath.Join(opts.Root, "internal/handler", opts.Names.SingularSnake+"_test.go"), genHandlerTest},
		{filepath.Join(opts.Root, "webui/src/hooks", "use"+opts.Names.PascalPlural+".ts"), genHooks},
		{filepath.Join(opts.Root, "webui/src/hooks", "use"+opts.Names.PascalPlural+".test.tsx"), genHooksTest},
	}

	planned := make([]PlannedFile, 0, len(specs))
	for _, spec := range specs {
		content, genErr := spec.gen(opts)
		if genErr != nil {
			return nil, genErr
		}
		planned = append(planned, PlannedFile{Path: spec.path, Content: content})
	}
	return planned, nil
}
