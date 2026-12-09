package manager

import (
	"io/fs"
	"os"
	"path/filepath"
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

func (c *Component) WriteFile(path string, content []byte, permissions fs.FileMode) error {
	return os.WriteFile(path, content, permissions)
}

func (c *Component) Move(sourcePath string, destinationPath string) error {
	return os.Rename(sourcePath, destinationPath)
}

func (c *Component) Remove(path string) error {
	return os.Remove(path)
}
