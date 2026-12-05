package scaffold

import (
	"fmt"
	"go/format"
	"os"
	"path/filepath"
)

type PlannedFile struct {
	Path    string
	Content string
}

func WriteFile(opts Options, path, content string) error {
	if opts.Force {
		return writeBytes(path, []byte(content))
	}
	if _, statErr := os.Stat(path); statErr == nil {
		return fmt.Errorf("%s exists (use --force to overwrite)", Rel(opts.Root, path))
	} else if !os.IsNotExist(statErr) {
		return fmt.Errorf("stat %s: %w", path, statErr)
	}
	return writeBytes(path, []byte(content))
}

func writeBytes(path string, data []byte) error {
	if err := EnsureDir(filepath.Dir(path)); err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

func FormatGo(filename string, src []byte) ([]byte, error) {
	formatted, err := format.Source(src)
	if err != nil {
		return nil, fmt.Errorf("format %s: %w", filename, err)
	}
	return formatted, nil
}

func FormatGoString(filename, src string) (string, error) {
	out, err := FormatGo(filename, []byte(src))
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func BuildGo(filename, src string) (string, error) {
	return FormatGoString(filename, src)
}
