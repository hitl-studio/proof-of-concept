package project

import (
	"fmt"
	"path/filepath"
	"strings"

	"poc/internal/core/fs"
	"poc/internal/core/fs/tools"
)

const (
	materializationSnapshotSuffix = ".new"
	materializationBackupSuffix   = ".old"
	materializationFileMode       = 0o644
	materializationDirectoryMode  = 0o755
)

type Container interface {
	MakeReadTool() tools.Read
	MakeListTool() tools.List
	MakeSearchTool() tools.Search
	MakeFileManager() *fs.Manager
}

type Config struct {
	ProjectStateDirectory string
	VersionControlFolder  string
}

type Service struct {
	container Container
	config    Config
	root      string
}

func New(
	container Container,
	config Config,
	root string,
) (Service, error) {

	if strings.TrimSpace(root) == "" {
		return Service{}, fmt.Errorf("project root is empty")
	}

	absoluteRoot, err := filepath.Abs(root)
	if err != nil {
		return Service{}, fmt.Errorf("resolve project root absolute path: %w", err)
	}

	fileManager := container.MakeFileManager()
	resolvedRoot, err := fileManager.ResolveSymlinks(absoluteRoot)
	if err != nil {
		return Service{}, fmt.Errorf("resolve project root symlinks: %w", err)
	}

	info, err := fileManager.Info(resolvedRoot)
	if err != nil {
		return Service{}, fmt.Errorf("get project root info: %w", err)
	}
	if !info.IsDir() {
		return Service{}, fmt.Errorf("project root %q is not a directory", resolvedRoot)
	}

	return Service{
		container: container,
		config:    config,
		root:      filepath.Clean(resolvedRoot),
	}, nil
}
