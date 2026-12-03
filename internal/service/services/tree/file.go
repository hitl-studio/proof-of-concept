package tree

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func (s Service) fileExists(
	overlay *overlay,
	relativePath string,
	absolutePath string,
) (bool, error) {

	if state, known := overlay.files[relativePath]; known {
		return state != nil && state.current.exists, nil
	}

	_, err := s.Container.MakeFileManager().Info(absolutePath)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}

	return false, err
}

func resolveProjectPath(rootPath string, path string) (string, string, error) {
	if path == "" {
		return "", "", fmt.Errorf("path is empty")
	}
	if filepath.IsAbs(path) {
		return "", "", fmt.Errorf("path %q is absolute", path)
	}

	nativePath := filepath.Clean(filepath.FromSlash(path))
	if nativePath == "." {
		return "", "", fmt.Errorf("path %q points to the project root", path)
	}

	absolutePath := filepath.Join(rootPath, nativePath)
	relativeToRoot, err := filepath.Rel(rootPath, absolutePath)
	if err != nil {
		return "", "", fmt.Errorf("resolve path relative to project root: %w", err)
	}
	if relativeToRoot == ".." || strings.HasPrefix(
		relativeToRoot,
		".."+string(os.PathSeparator),
	) {
		return "", "", fmt.Errorf("path %q is outside the project", path)
	}

	return filepath.ToSlash(nativePath), absolutePath, nil
}

func (s Service) loadFile(
	overlay *overlay,
	relativePath string,
	absolutePath string,
) (*fileState, error) {

	if state, known := overlay.files[relativePath]; known {
		if state == nil || !state.current.exists {
			return nil, fmt.Errorf("file does not exist")
		}
		return state, nil
	}

	content, err := s.Container.MakeFileManager().ReadFile(absolutePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("file does not exist")
		}
		return nil, fmt.Errorf("read file: %w", err)
	}

	version := fileVersion{
		path:    relativePath,
		content: string(content),
		exists:  true,
	}
	state := &fileState{
		base:    version,
		current: version,
	}
	overlay.files[relativePath] = state

	return state, nil
}
