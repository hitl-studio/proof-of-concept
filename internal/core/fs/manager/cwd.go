package manager

import (
	"fmt"
	"io/fs"
	"path/filepath"
)

func (c *Component) CreateDirectoryInCwd(
	path string,
	permissions fs.FileMode,
) (string, error) {

	currentDirectory, err := c.CurrentDirectory()
	if err != nil {
		return "", fmt.Errorf("get current directory: %w", err)
	}

	directory := filepath.Join(currentDirectory, path)

	if err := c.CreateDirectory(directory, permissions); err != nil {
		return "", fmt.Errorf("create directory: %w", err)
	}

	return directory, nil
}
