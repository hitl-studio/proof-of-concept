package project

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"poc/internal/domain/models"
)

func (s Service) resolveProjectPath(path string) (string, error) {
	fileManager := s.container.MakeFileManager()
	relative, err := fileManager.NormalizeRelativePath(path)
	if err != nil {
		return "", err
	}
	if relative == "." {
		return "", fmt.Errorf("path points to the project root")
	}
	if fileManager.ContainsAnyPathSegment(
		relative,
		s.config.VersionControlFolder,
		s.config.ProjectStateDirectory,
	) {
		return "", fmt.Errorf("path %q points to an internal project path", path)
	}

	return filepath.Join(s.root, filepath.FromSlash(relative)), nil
}

func (s Service) resolveExistingProjectPath(path string) (string, error) {
	fileManager := s.container.MakeFileManager()
	resolved, err := fileManager.ResolveExisting(s.root, path)
	if err != nil {
		return "", err
	}

	relative, err := filepath.Rel(s.root, resolved)
	if err != nil {
		return "", err
	}
	if fileManager.ContainsAnyPathSegment(
		relative,
		s.config.VersionControlFolder,
		s.config.ProjectStateDirectory,
	) {
		return "", fmt.Errorf("path %q resolves to an internal project path", path)
	}

	return resolved, nil
}

func linkPathInfo(path string) (fs.FileInfo, bool, error) {
	info, err := os.Lstat(path)
	if err == nil {
		return info, true, nil
	}
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	return nil, false, err
}

func mergeMaterializationPaths(
	files map[string]models.VirtualFile,
	paths map[string]struct{},
) map[string]struct{} {
	result := make(map[string]struct{}, len(files)+len(paths))
	for path := range files {
		result[path] = struct{}{}
	}
	for path := range paths {
		result[path] = struct{}{}
	}
	return result
}
