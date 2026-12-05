package scaffold_test

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/wasinuddy/ai-b2b-saas-template/tools/scaffold"
)

func TestScaffoldEndToEndPassesDownstreamGates(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping end-to-end scaffold compilation test in short mode")
	}
	t.Parallel()

	repoRoot := findRepoRoot(t)
	tempRepo := t.TempDir()

	for _, rel := range []string{
		"go.mod",
		"go.sum",
		".golangci.yml",
		".testcoverage.yml",
		".spectral.yaml",
		"scripts/spectral",
		"migrations",
		"seeds",
		"cmd",
		"internal",
	} {
		copyTree(t, filepath.Join(repoRoot, rel), filepath.Join(tempRepo, rel))
	}

	opts, err := scaffold.ResolveOptions("widget", "", "", tempRepo, false, false, ioDiscard{})
	if err != nil {
		t.Fatalf("ResolveOptions() error = %v", err)
	}
	planned, err := scaffold.Run(opts)
	if err != nil {
		t.Fatalf("scaffold.Run() error = %v", err)
	}
	if len(planned) != 12 {
		t.Fatalf("planned file count = %d, want 12", len(planned))
	}

	registerSwagTag(t, filepath.Join(tempRepo, "cmd/api/main.go"), "widgets", "Widget operations.")

	toolsDir := filepath.Join(repoRoot, "tools")
	toolsMod := filepath.Join(toolsDir, "go.mod")
	runCmd(t, tempRepo, "go", "tool", "-modfile="+toolsMod, "swag",
		"init", "-q", "-g", "api/main.go", "-d", "cmd,internal",
		"--parseInternal", "--requiredByDefault", "--outputTypes", "yaml", "-o", "api",
	)

	openapi3Bin := filepath.Join(tempRepo, "bin", "openapi3")
	runCmd(t, toolsDir, "go", "build", "-o", openapi3Bin, "./cmd/openapi3")
	runCmd(t, tempRepo, openapi3Bin, "-in", "api/swagger.yaml", "-out", "api/openapi.yaml")

	spectralBin := filepath.Join(repoRoot, "webui", "node_modules", ".bin", "spectral")
	if _, statErr := os.Stat(spectralBin); statErr == nil {
		runCmd(t, tempRepo, spectralBin, "lint", "api/swagger.yaml", "--ruleset", ".spectral.yaml", "--fail-severity=warn")
	}

	apilintBin := filepath.Join(tempRepo, "bin", "apilint")
	runCmd(t, toolsDir, "go", "build", "-o", apilintBin, "./cmd/apilint")
	runCmd(t, tempRepo, "go", "vet", "-vettool="+apilintBin, "./...")

	runCmd(t, tempRepo, "go", "tool", "-modfile="+toolsMod, "golangci-lint", "run", "--allow-parallel-runners",
		"./internal/model", "./internal/repository", "./internal/platform/gormrepo", "./internal/service", "./internal/handler",
	)

	runCmd(t, tempRepo, "go", "test",
		"-skip", "TestRoutesMatchSpec|TestEverySpecOperationHasContractCoverage|TestMalformedJSONBodies",
		"-coverprofile=coverage.out",
		"./internal/platform/database", "./internal/platform/gormrepo", "./internal/service", "./internal/handler",
	)
	runCmd(t, tempRepo, "go", "tool", "-modfile="+toolsMod, "go-test-coverage", "--config=.testcoverage.yml")

	verifyGeneratedWebUIHooks(t, repoRoot, tempRepo)
}

func verifyGeneratedWebUIHooks(t *testing.T, repoRoot, tempRepo string) {
	t.Helper()
	nodeModules := filepath.Join(repoRoot, "webui", "node_modules")
	if _, err := os.Stat(nodeModules); err != nil {
		return
	}

	tempWeb := filepath.Join(tempRepo, "webui")
	for _, rel := range []string{
		"package.json",
		"tsconfig.json",
		"tsconfig.app.json",
		"tsconfig.node.json",
		"tsconfig.e2e.json",
		"vite.config.ts",
		"eslint.config.js",
		"e2e",
		"src",
	} {
		srcPath := filepath.Join(repoRoot, "webui", rel)
		if _, err := os.Stat(srcPath); err != nil {
			continue
		}
		copyTree(t, srcPath, filepath.Join(tempWeb, rel))
	}
	opts, err := scaffold.ResolveOptions("widget", "", "", tempRepo, false, true, ioDiscard{})
	if err != nil {
		t.Fatalf("ResolveOptions(force) error = %v", err)
	}
	if _, runErr := scaffold.Run(opts); runErr != nil {
		t.Fatalf("scaffold.Run(force) error = %v", runErr)
	}
	if symlinkErr := os.Symlink(nodeModules, filepath.Join(tempWeb, "node_modules")); symlinkErr != nil {
		t.Fatalf("symlink node_modules: %v", symlinkErr)
	}

	binDir := filepath.Join(tempWeb, "node_modules", ".bin")
	runCmd(t, tempWeb, filepath.Join(binDir, "openapi-typescript"), "../api/openapi.yaml", "-o", "src/types/api.gen.ts")
	runCmd(t, tempWeb, filepath.Join(binDir, "tsc"), "-b")
	runCmd(t, tempWeb, filepath.Join(binDir, "eslint"), "src/hooks/useWidgets.ts", "src/hooks/useWidgets.test.tsx")
	runCmd(t, tempWeb, filepath.Join(binDir, "vitest"), "run",
		"src/hooks/useWidgets.test.tsx",
		"--coverage.include=src/hooks/useWidgets.ts",
	)
}

func findRepoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

func copyTree(t *testing.T, src, dst string) {
	t.Helper()
	info, err := os.Stat(src)
	if err != nil {
		t.Fatalf("stat %s: %v", src, err)
	}
	if !info.IsDir() {
		copyFile(t, src, dst, info.Mode())
		return
	}
	err = filepath.WalkDir(src, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, relErr := filepath.Rel(src, path)
		if relErr != nil {
			return relErr
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o750)
		}
		fi, infoErr := d.Info()
		if infoErr != nil {
			return infoErr
		}
		copyFile(t, path, target, fi.Mode())
		return nil
	})
	if err != nil {
		t.Fatalf("copyTree %s -> %s: %v", src, dst, err)
	}
}

func copyFile(t *testing.T, src, dst string, mode fs.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
		t.Fatalf("mkdir %s: %v", dst, err)
	}
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatalf("read %s: %v", src, err)
	}
	if err := os.WriteFile(dst, data, mode.Perm()); err != nil {
		t.Fatalf("write %s: %v", dst, err)
	}
}

func runCmd(t *testing.T, dir string, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s %v failed: %v\n%s", name, args, err, out)
	}
}

func registerSwagTag(t *testing.T, mainGoPath, tagName, description string) {
	t.Helper()
	raw, err := os.ReadFile(mainGoPath)
	if err != nil {
		t.Fatalf("read %s: %v", mainGoPath, err)
	}
	const anchor = "package main\n"
	tagComments := "//\t@tag.name\t\t\t" + tagName + "\n//\t@tag.description\t" + description + "\n"
	updated := bytesReplaceOnce(t, string(raw), anchor, tagComments+anchor)
	if writeErr := os.WriteFile(mainGoPath, []byte(updated), 0o644); writeErr != nil {
		t.Fatalf("write %s: %v", mainGoPath, writeErr)
	}
}

func bytesReplaceOnce(t *testing.T, s, old, repl string) string {
	t.Helper()
	for i := 0; i+len(old) <= len(s); i++ {
		if s[i:i+len(old)] == old {
			return s[:i] + repl + s[i+len(old):]
		}
	}
	t.Fatalf("anchor %q not found", old)
	return ""
}
