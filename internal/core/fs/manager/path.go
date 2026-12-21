package manager

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

func (c *Component) AbbreviateHomePath(path string) string {
	if runtime.GOOS == "windows" {
		return path
	}

	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return path
	}

	relative, err := filepath.Rel(home, path)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return path
	}
	if relative == "." {
		return "~"
	}

	return filepath.Join("~", relative)
}

func (c *Component) ResolveExisting(
	root string,
	path string,
) (string, error) {

	relative, err := c.NormalizeRelativePath(path)
	if err != nil {
		return "", err
	}

	resolved, err := c.ResolveSymlinks(
		filepath.Join(root, filepath.FromSlash(relative)),
	)
	if err != nil {
		return "", err
	}
	if err := ensureWithinRoot(root, resolved); err != nil {
		return "", err
	}

	return resolved, nil
}

func (c *Component) ContainsAnyPathSegment(path string, segments ...string) bool {
	for part := range strings.SplitSeq(filepath.ToSlash(path), "/") {
		if slices.Contains(segments, part) {
			return true
		}
	}

	return false
}

func (c *Component) NormalizeRelativePath(path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", fmt.Errorf("path is empty")
	}

	nativePath := filepath.FromSlash(path)
	if filepath.IsAbs(nativePath) {
		return "", fmt.Errorf("absolute path %q is not allowed", path)
	}

	clean := filepath.Clean(nativePath)
	if clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path %q escapes root", path)
	}

	return filepath.ToSlash(clean), nil
}

func ensureWithinRoot(root string, path string) error {
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return err
	}
	if relative == ".." ||
		strings.HasPrefix(relative, ".."+string(filepath.Separator)) ||
		filepath.IsAbs(relative) {
		return fmt.Errorf("path %q escapes root %q", path, root)
	}

	return nil
}
