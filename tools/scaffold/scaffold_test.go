package scaffold_test

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wasinuddy/ai-b2b-saas-template/tools/apilint"
	"github.com/wasinuddy/ai-b2b-saas-template/tools/scaffold"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestParseNamesPluralization(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name, plural          string
		wantPascal, wantParam string
	}{
		{name: "project", wantPascal: "Project", wantParam: "projectId"},
		{name: "category", wantPascal: "Category", wantParam: "categoryId"},
		{name: "api-key", wantPascal: "APIKey", wantParam: "apiKeyId"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := scaffold.ParseNames(tc.name, tc.plural)
			if err != nil {
				t.Fatalf("ParseNames() error = %v", err)
			}
			if got.PascalSingular != tc.wantPascal {
				t.Fatalf("PascalSingular = %q, want %q", got.PascalSingular, tc.wantPascal)
			}
			if got.ParamID != tc.wantParam {
				t.Fatalf("ParamID = %q, want %q", got.ParamID, tc.wantParam)
			}
			if tc.name == "project" && got.PluralKebab != "projects" {
				t.Fatalf("PluralKebab = %q, want projects", got.PluralKebab)
			}
			if tc.name == "category" && got.PluralKebab != "categories" {
				t.Fatalf("PluralKebab = %q, want categories", got.PluralKebab)
			}
			if tc.name == "api-key" && got.PluralKebab != "api-keys" {
				t.Fatalf("PluralKebab = %q, want api-keys", got.PluralKebab)
			}
		})
	}
}

func TestNextSQLPrefix(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	got, err := scaffold.NextSQLPrefix(dir)
	if err != nil {
		t.Fatalf("NextSQLPrefix() error = %v", err)
	}
	if got != "0001" {
		t.Fatalf("NextSQLPrefix() = %q, want 0001", got)
	}

	if err := os.WriteFile(filepath.Join(dir, "0001_init.sql"), []byte("--"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "0002_more.sql"), []byte("--"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err = scaffold.NextSQLPrefix(dir)
	if err != nil {
		t.Fatalf("NextSQLPrefix() error = %v", err)
	}
	if got != "0003" {
		t.Fatalf("NextSQLPrefix() = %q, want 0003", got)
	}
}

func TestDryRunDoesNotWrite(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeModule(t, root)

	var buf bytes.Buffer
	opts, err := scaffold.ResolveOptions("widget", "", "", root, true, false, &buf)
	if err != nil {
		t.Fatalf("ResolveOptions() error = %v", err)
	}
	if _, err := scaffold.Run(opts); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "internal/model/widget.go")); !os.IsNotExist(err) {
		t.Fatal("dry-run wrote model file")
	}
}

func TestRefusesOverwriteWithoutForce(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeModule(t, root)

	opts, err := scaffold.ResolveOptions("widget", "", "", root, false, false, ioDiscard{})
	if err != nil {
		t.Fatalf("ResolveOptions() error = %v", err)
	}
	if _, err := scaffold.Run(opts); err != nil {
		t.Fatalf("first Run() error = %v", err)
	}
	if _, err := scaffold.Run(opts); err == nil {
		t.Fatal("second Run() error = nil, want exists error")
	}
}

func TestGeneratedGoMeetsConventions(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeModule(t, root)
	opts, err := scaffold.ResolveOptions("widget", "", "", root, false, false, ioDiscard{})
	if err != nil {
		t.Fatalf("ResolveOptions() error = %v", err)
	}
	planned, err := scaffold.Run(opts)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	for _, file := range planned {
		if !strings.HasSuffix(file.Path, ".go") {
			continue
		}
		assertGoFile(t, file.Path, file.Content)
	}

	modelDir := filepath.Join(root, "internal/model")
	analysistest.Run(t, modelDir, apilint.Analyzer)
}

type ioDiscard struct{}

func (ioDiscard) Write(p []byte) (int, error) { return len(p), nil }

func writeModule(t *testing.T, root string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/widget\n\ngo 1.22\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"migrations", "seeds"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

func assertGoFile(t *testing.T, filename, content string) {
	t.Helper()
	formatted, err := format.Source([]byte(content))
	if err != nil {
		t.Fatalf("format %s: %v", filename, err)
	}
	if string(formatted) != content {
		t.Fatalf("%s is not gofmt-clean", filename)
	}

	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filename, content, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse %s: %v", filename, err)
	}

	if strings.Contains(filepath.ToSlash(filename), "/internal/model/") {
		ast.Inspect(f, func(n ast.Node) bool {
			field, ok := n.(*ast.Field)
			if !ok || field.Tag == nil {
				return true
			}
			if strings.Contains(field.Tag.Value, "json:") {
				t.Fatalf("%s: model must not contain json tags", filename)
			}
			return true
		})
	}

	ast.Inspect(f, func(n ast.Node) bool {
		fn, ok := n.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			return true
		}
		start := fset.Position(fn.Body.Lbrace).Line
		end := fset.Position(fn.Body.Rbrace).Line
		if end-start > 55 {
			t.Fatalf("%s: %s has %d lines, want <= 55", filename, fn.Name.Name, end-start)
		}
		return true
	})

	if strings.Contains(filepath.ToSlash(filename), "/internal/handler/") && !strings.HasSuffix(filename, "_test.go") {
		for _, decl := range f.Decls {
			genDecl, ok := decl.(*ast.FuncDecl)
			if !ok || genDecl.Recv == nil || !genDecl.Name.IsExported() {
				continue
			}
			doc := genDecl.Doc
			if doc == nil {
				t.Fatalf("%s: exported handler method %s missing swag comments", filename, genDecl.Name.Name)
			}
			text := doc.Text()
			if !strings.Contains(text, "@Router") || !strings.Contains(text, "@Success") || !strings.Contains(text, "@Failure") {
				t.Fatalf("%s: %s missing @Router/@Success/@Failure", filename, genDecl.Name.Name)
			}
			if !strings.Contains(text, "ErrorResponse") {
				t.Fatalf("%s: %s missing ErrorResponse failure", filename, genDecl.Name.Name)
			}
		}
	}
}
