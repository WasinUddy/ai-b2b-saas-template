package apilint

import (
	"go/ast"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/analysis"
)

func checkNoComments(pass *analysis.Pass) {
	for _, file := range pass.Files {
		if isGeneratedGoFile(file) {
			continue
		}
		filename := filepath.ToSlash(pass.Fset.Position(file.Pos()).Filename)
		inTestdata := strings.Contains(filename, "/testdata/")
		allowSwag := !strings.HasSuffix(filename, "_test.go") &&
			(strings.HasSuffix(pass.Pkg.Path(), "/internal/handler") || strings.HasSuffix(filename, "/cmd/api/main.go"))

		for _, group := range file.Comments {
			for _, comment := range group.List {
				text, skip := normalizeTestdataComment(comment.Text, inTestdata)
				if skip || isAllowedGoComment(text, allowSwag) {
					continue
				}
				pass.Reportf(
					comment.Pos(),
					"no-comments: comments are banned; make code self-explanatory, encode constraints in types/lints/tests, or use '// why: <external constraint>'",
				)
			}
		}
	}
}

func isGeneratedGoFile(file *ast.File) bool {
	for _, group := range file.Comments {
		if group.Pos() > file.Package {
			break
		}
		for _, comment := range group.List {
			trimmed := strings.TrimSpace(strings.TrimPrefix(comment.Text, "//"))
			if strings.HasPrefix(trimmed, "Code generated ") && strings.HasSuffix(trimmed, " DO NOT EDIT.") {
				return true
			}
		}
	}
	return false
}

func normalizeTestdataComment(text string, inTestdata bool) (string, bool) {
	if !inTestdata {
		return text, false
	}
	idx := strings.Index(text, "// want ")
	if idx < 0 {
		return text, false
	}
	prefix := strings.TrimSpace(text[:idx])
	if prefix == "" {
		return "", true
	}
	return prefix, false
}

func isAllowedGoComment(text string, allowSwag bool) bool {
	if !strings.HasPrefix(text, "//") {
		return false
	}
	raw := strings.TrimPrefix(text, "//")
	if strings.HasPrefix(raw, "go:") || strings.HasPrefix(raw, "nolint:") {
		return true
	}
	trimmed := strings.TrimSpace(raw)
	if allowSwag && strings.HasPrefix(trimmed, "@") {
		return true
	}
	if after, ok := strings.CutPrefix(trimmed, "why:"); ok {
		return strings.TrimSpace(after) != ""
	}
	return false
}
