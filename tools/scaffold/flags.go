package scaffold

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func ParseFlags(args []string, stdout io.Writer) (Options, error) {
	fs := flag.NewFlagSet("scaffold", flag.ContinueOnError)
	fs.SetOutput(stdout)

	name := fs.String("name", "", "singular resource name (required)")
	plural := fs.String("plural", "", "plural resource name (optional)")
	module := fs.String("module", "", "Go module path (default: from go.mod)")
	root := fs.String("root", "", "repository root (default: cwd)")
	dryRun := fs.Bool("dry-run", false, "print planned files without writing")
	force := fs.Bool("force", false, "overwrite existing files")

	fs.Usage = func() {
		fmt.Fprintln(stdout, "Usage: scaffold --name <singular> [options]")
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		return Options{}, err
	}
	if strings.TrimSpace(*name) == "" {
		fs.Usage()
		return Options{}, fmt.Errorf("--name is required")
	}

	return ResolveOptions(*name, *plural, *module, *root, *dryRun, *force, stdout)
}

func Main(args []string) int {
	if err := RunCLI(args, os.Stdout, os.Stderr); err != nil {
		return 1
	}
	return 0
}
