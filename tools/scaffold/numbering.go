package scaffold

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
)

var migrationPrefixRE = regexp.MustCompile(`^(\d{4})_.+\.sql$`)

func NextSQLPrefix(dir string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return "0001", nil
		}
		return "", fmt.Errorf("read %s: %w", dir, err)
	}

	var nums []int
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		matches := migrationPrefixRE.FindStringSubmatch(entry.Name())
		if len(matches) != 2 {
			continue
		}
		n, convErr := strconv.Atoi(matches[1])
		if convErr != nil {
			continue
		}
		nums = append(nums, n)
	}
	if len(nums) == 0 {
		return "0001", nil
	}
	sort.Ints(nums)
	next := nums[len(nums)-1] + 1
	if next > 9999 {
		return "", fmt.Errorf("migration prefix overflow in %s", dir)
	}
	return fmt.Sprintf("%04d", next), nil
}

func EnsureDir(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("mkdir %s: %w", dir, err)
	}
	return nil
}

func Rel(root string, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return rel
}
