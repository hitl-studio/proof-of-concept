package container

import (
	"context"
	"fmt"
	"path/filepath"
	"poc/internal/core/fs"
	"poc/internal/core/storages/sqlite"
	"poc/internal/data/storages/graph"
)

const (
	stateDirectoryName      = ".hitl"
	conversationStorageName = "conversation.db"
	graphStorageName        = "graph.db"
	graphStorageSchemaPath  = "schemas/semantic_graph.sql"
)

// Scope

func (c *Composition) MakeFileManager() *fs.Manager {
	if c.fileSystem != nil {
		return c.fileSystem
	}

	c.fileSystem = &fs.Manager{}
	return c.fileSystem
}

func (c *Composition) MakeConversationStorage(ctx context.Context) (*sqlite.DB, error) {
	if c.conversationStorage != nil {
		return c.conversationStorage, nil
	}

	fs := c.MakeFileManager()
	path, err := fs.CreateDirectoryInCwd(stateDirectoryName, 0o700)

	if err != nil {
		return nil, fmt.Errorf("create directory in cwd: %w", err)
	}

	path = filepath.Join(path, conversationStorageName)

	c.conversationStorage, err = c.MakeSQLiteStorage(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("make sqlite storage: %w", err)
	}

	return c.conversationStorage, nil
}

func (c *Composition) MakeGraphStorage(ctx context.Context) (*graph.DB, error) {
	if c.graphStorage != nil {
		return c.graphStorage, nil
	}

	fs := c.MakeFileManager()
	path, err := fs.CreateDirectoryInCwd(stateDirectoryName, 0o700)

	if err != nil {
		return nil, fmt.Errorf("create directory in cwd: %w", err)
	}

	path = filepath.Join(path, graphStorageName)
	storage, err := c.MakeSQLiteGraphStorage(ctx, path)

	if err != nil {
		return nil, fmt.Errorf("make sqlite storage: %w", err)
	}

	if err := storage.ApplySchema(ctx, graphStorageSchemaPath); err != nil {
		_ = storage.Close()
		return nil, fmt.Errorf("apply graph storage schema: %w", err)
	}

	c.graphStorage = storage
	return storage, nil
}

// Transient

func (c *Composition) MakeSQLiteGraphStorage(ctx context.Context, path string) (*graph.DB, error) {
	absolutePath, err := filepath.Abs(path)

	if err != nil {
		return nil, fmt.Errorf("resolve sqlite path: %w", err)
	}

	absolutePath = filepath.Clean(absolutePath)
	storage, err := c.MakeSQLiteStorage(ctx, path)

	if err != nil {
		return nil, err
	}

	return &graph.DB{DB: storage}, nil
}

func (c *Composition) MakeSQLiteStorage(ctx context.Context, path string) (*sqlite.DB, error) {
	absolutePath, err := filepath.Abs(path)

	if err != nil {
		return nil, fmt.Errorf("resolve sqlite path: %w", err)
	}

	absolutePath = filepath.Clean(absolutePath)
	storage, err := sqlite.Open(ctx, absolutePath)

	if err != nil {
		return nil, err
	}

	return storage, nil
}
