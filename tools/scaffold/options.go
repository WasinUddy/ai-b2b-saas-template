package scaffold

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type Options struct {
	Name   string
	Plural string
	Module string
	Root   string
	DryRun bool
	Force  bool
	Names  Names
	Out    io.Writer
}

func ResolveOptions(name, plural, module, root string, dryRun, force bool, out io.Writer) (Options, error) {
	if out == nil {
		out = os.Stdout
	}
	root = strings.TrimSpace(root)
	if root == "" {
		wd, err := os.Getwd()
		if err != nil {
			return Options{}, fmt.Errorf("getwd: %w", err)
		}
		root = wd
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return Options{}, fmt.Errorf("abs root: %w", err)
	}

	module = strings.TrimSpace(module)
	if module == "" {
		module, err = readModule(root)
		if err != nil {
			return Options{}, err
		}
	}

	names, err := ParseNames(name, plural)
	if err != nil {
		return Options{}, err
	}

	return Options{
		Name:   name,
		Plural: plural,
		Module: module,
		Root:   root,
		DryRun: dryRun,
		Force:  force,
		Names:  names,
		Out:    out,
	}, nil
}

func readModule(root string) (string, error) {
	path := filepath.Join(root, "go.mod")
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("read go.mod: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "module ")), nil
		}
	}
	if scanErr := scanner.Err(); scanErr != nil {
		return "", fmt.Errorf("scan go.mod: %w", scanErr)
	}
	return "", fmt.Errorf("module line not found in %s", path)
}
