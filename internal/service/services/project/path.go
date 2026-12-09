package project

import (
	"fmt"
	"path/filepath"
)

func (s Service) resolveExisting(path string) (string, error) {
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
