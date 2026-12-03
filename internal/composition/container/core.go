package container

import (
	"context"
	"fmt"
	"path/filepath"
	"poc/internal/core/fs"
	"poc/internal/core/storages/file"
	"poc/internal/core/storages/sqlite"
)

// Scope

func (c *Composition) MakeFileManager() *fs.Manager {
	if c.fileSystem != nil {
		return c.fileSystem
	}

	c.fileSystem = &fs.Manager{}
	return c.fileSystem
}

// Transient

func (c *Composition) MakeFileStorage(
	directoryName string,
	storageName string,
) (*file.Storage, error) {

	fs := c.MakeFileManager()
	path, err := fs.CreateDirectoryInCwd(directoryName, 0o700)

	if err != nil {
		return nil, fmt.Errorf("create directory in cwd: %w", err)
	}

	path = filepath.Join(path, storageName)
	absolutePath, err := filepath.Abs(path)

	storage, err := file.Open(c, absolutePath, 0o700)

	if err != nil {
		return nil, fmt.Errorf("open file storage: %w", err)
	}

	return storage, nil
}

func (c *Composition) MakeSQLiteStorage(
	ctx context.Context,
	directoryName string,
	storageName string,
	schemaPath string,
) (*sqlite.DB, error) {

	fs := c.MakeFileManager()
	path, err := fs.CreateDirectoryInCwd(directoryName, 0o700)

	if err != nil {
		return nil, fmt.Errorf("create directory in cwd: %w", err)
	}

	path = filepath.Join(path, storageName)
	absolutePath, err := filepath.Abs(path)

	if err != nil {
		return nil, fmt.Errorf("resolve sqlite path: %w", err)
	}

	absolutePath = filepath.Clean(absolutePath)
	storage, err := sqlite.Open(ctx, absolutePath)

	if err != nil {
		return nil, fmt.Errorf("open sqlite file: %w", err)
	}

	if err := storage.ApplySchema(ctx, schemaPath); err != nil {
		_ = storage.Close()
		return nil, fmt.Errorf("apply conversation storage schema: %w", err)
	}

	return storage, nil
}
