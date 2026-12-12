package project

import (
	"context"
	"fmt"
	"strings"

	"poc/internal/domain/models"
)

func (s Service) ReadFile(
	ctx context.Context,
	path string,
) (models.TextFile, error) {

	if err := ctx.Err(); err != nil {
		return models.TextFile{}, err
	}

	fileManager := s.container.MakeFileManager()
	relative, err := fileManager.NormalizeRelativePath(path)
	if err != nil {
		return models.TextFile{}, fmt.Errorf("normalize project file path: %w", err)
	}

	absolute, err := s.resolveExistingProjectPath(relative)
	if err != nil {
		return models.TextFile{}, fmt.Errorf("resolve project file: %w", err)
	}

	file, err := s.container.
		MakeReadTool().
		Execute(ctx, absolute, relative)
	if err != nil {
		return models.TextFile{}, fmt.Errorf("read project file %q: %w", relative, err)
	}

	return file, nil
}

func (s Service) ListDirectory(
	ctx context.Context,
	path string,
) (models.Directory, error) {

	if err := ctx.Err(); err != nil {
		return models.Directory{}, err
	}
	if strings.TrimSpace(path) == "" {
		path = "."
	}

	fileManager := s.container.MakeFileManager()
	relative, err := fileManager.NormalizeRelativePath(path)
	if err != nil {
		return models.Directory{}, fmt.Errorf("normalize project directory path: %w", err)
	}

	absolute, err := s.resolveExistingProjectPath(relative)
	if err != nil {
		return models.Directory{}, fmt.Errorf("resolve project directory: %w", err)
	}

	directory, err := s.container.
		MakeListTool().
		Execute(ctx, absolute, relative)
	if err != nil {
		return models.Directory{}, fmt.Errorf("list project directory: %w", err)
	}

	return directory, nil
}

func (s Service) Search(
	ctx context.Context,
	query string,
	path string,
	maxResults int,
) (models.SearchResult, error) {

	if err := ctx.Err(); err != nil {
		return models.SearchResult{}, err
	}
	if strings.TrimSpace(path) == "" {
		path = "."
	}

	fileManager := s.container.MakeFileManager()
	relative, err := fileManager.NormalizeRelativePath(path)
	if err != nil {
		return models.SearchResult{}, fmt.Errorf("normalize project search path: %w", err)
	}

	absolute, err := s.resolveExistingProjectPath(relative)
	if err != nil {
		return models.SearchResult{}, fmt.Errorf("resolve project search path: %w", err)
	}

	result, err := s.container.
		MakeSearchTool().
		Execute(ctx, absolute, relative, query, maxResults)
	if err != nil {
		return models.SearchResult{}, fmt.Errorf("search project files: %w", err)
	}

	return result, nil
}
