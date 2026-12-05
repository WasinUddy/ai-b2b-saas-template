package scaffold

import (
	"fmt"
	"io"
)

func Run(opts Options) ([]PlannedFile, error) {
	planned, err := Plan(opts)
	if err != nil {
		return nil, err
	}

	for _, file := range planned {
		rel := Rel(opts.Root, file.Path)
		if opts.DryRun {
			fmt.Fprintf(opts.Out, "would write %s\n", rel)
			continue
		}
		if writeErr := WriteFile(opts, file.Path, file.Content); writeErr != nil {
			return planned, writeErr
		}
		fmt.Fprintf(opts.Out, "wrote %s\n", rel)
	}

	PrintPostScaffoldInstructions(opts.Out, opts)
	return planned, nil
}

func RunCLI(args []string, stdout, stderr io.Writer) error {
	opts, err := ParseFlags(args, stdout)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return err
	}
	_, runErr := Run(opts)
	return runErr
}
