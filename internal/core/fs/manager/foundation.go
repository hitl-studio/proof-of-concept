package manager

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
)

func (c *Component) CurrentDirectory() (string, error) {
	return os.Getwd()
}

func (c *Component) ResolveSymlinks(path string) (string, error) {
	return filepath.EvalSymlinks(path)
}

func (c *Component) CreateDirectory(path string, permissions fs.FileMode) error {
	return os.MkdirAll(path, permissions)
}

func (c *Component) Info(path string) (fs.FileInfo, error) {
	return os.Stat(path)
}

func (c *Component) ListDirectory(path string) ([]fs.DirEntry, error) {
	return os.ReadDir(path)
}

func (c *Component) ReadFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}

func (c *Component) WriteFile(
	path string,
	content []byte,
	permissions fs.FileMode,
) (resultErr error) {
	_, err := os.Lstat(path)
	isNewFile := errors.Is(err, fs.ErrNotExist)
	if err != nil && !isNewFile {
		return err
	}

	file, err := os.OpenFile(
		path,
		os.O_WRONLY|os.O_CREATE|os.O_TRUNC,
		permissions,
	)
	if err != nil {
		return err
	}

	defer func() {
		resultErr = errors.Join(resultErr, file.Close())
		if resultErr != nil && isNewFile {
			resultErr = errors.Join(resultErr, c.RemovePaths(path))
		}
	}()

	if isNewFile {
		if err := file.Chmod(permissions); err != nil {
			return err
		}
	}

	written, err := file.Write(content)
	if err != nil {
		return err
	}
	if written != len(content) {
		return io.ErrShortWrite
	}
	if err := file.Sync(); err != nil {
		return err
	}

	return nil
}

func (c *Component) CopyFile(
	sourcePath string,
	destinationPath string,
) error {
	sourceInfo, err := os.Lstat(sourcePath)
	if err != nil {
		return err
	}
	if !sourceInfo.Mode().IsRegular() {
		return fmt.Errorf("source path %q is not a regular file", sourcePath)
	}

	content, err := c.ReadFile(sourcePath)
	if err != nil {
		return err
	}

	return c.WriteFile(
		destinationPath,
		content,
		sourceInfo.Mode().Perm(),
	)
}

func (c *Component) Move(sourcePath string, destinationPath string) error {
	return os.Rename(sourcePath, destinationPath)
}

func (c *Component) Remove(path string) error {
	return os.Remove(path)
}

func (c *Component) RemovePaths(paths ...string) error {
	errorsToJoin := make([]error, 0)

	for _, path := range slices.Backward(paths) {
		err := c.Remove(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			errorsToJoin = append(errorsToJoin, err)
		}
	}

	return errors.Join(errorsToJoin...)
}
