package fs

import (
	"fmt"
	io "io/fs"
	"os"
	"path/filepath"
)

type Manager struct{}

func New() *Manager {
	return &Manager{}
}

func (m *Manager) CurrentDirectory() (string, error) {
	return os.Getwd()
}

func (m *Manager) CreateDirectoryInCwd(
	relativePath string,
	permisson io.FileMode,
) (string, error) {
	currentDirectory, err := m.CurrentDirectory()

	if err != nil {
		return "", fmt.Errorf("get current directory: %w", err)
	}

	directory := filepath.Join(currentDirectory, relativePath)

	if err := m.CreateDirectory(directory, permisson); err != nil {
		return "", fmt.Errorf("create directory: %w", err)
	}

	return directory, nil
}

func (m *Manager) CreateDirectory(path string, permissions io.FileMode) error {
	return os.MkdirAll(path, permissions)
}

func (m *Manager) Info(path string) (io.FileInfo, error) {
	return os.Stat(path)
}

func (m *Manager) ListDirectory(path string) ([]io.DirEntry, error) {
	return os.ReadDir(path)
}

func (m *Manager) ReadFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}

func (m *Manager) WriteFile(path string, content []byte, permissions io.FileMode) error {
	return os.WriteFile(path, content, permissions)
}

func (m *Manager) Move(sourcePath string, destinationPath string) error {
	return os.Rename(sourcePath, destinationPath)
}

func (m *Manager) Remove(path string) error {
	return os.Remove(path)
}
