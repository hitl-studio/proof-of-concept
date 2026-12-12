package project

import (
	"fmt"

	"poc/internal/domain/models"
)

func (s Service) indexVirtualTree(
	tree models.VirtualTree,
) (map[string]models.VirtualFile, map[string]struct{}, error) {
	finalFiles := make(map[string]models.VirtualFile)
	sourcePaths := make(map[string]struct{})

	for index, file := range tree.Files {
		path, err := s.resolveProjectPath(file.Path)
		if err != nil {
			return nil, nil, fmt.Errorf("resolve virtual file %d path: %w", index, err)
		}

		switch file.Status {
		case models.VirtualFileStatusAdded:
			if err := addFinalMaterializationFile(finalFiles, path, file); err != nil {
				return nil, nil, err
			}

		case models.VirtualFileStatusModified:
			if err := addFinalMaterializationFile(finalFiles, path, file); err != nil {
				return nil, nil, err
			}
			sourcePaths[path] = struct{}{}

		case models.VirtualFileStatusDeleted:
			sourcePaths[path] = struct{}{}

		case models.VirtualFileStatusMoved:
			previousPath, err := s.resolveProjectPath(file.PreviousPath)
			if err != nil {
				return nil, nil, fmt.Errorf(
					"resolve moved virtual file %d previous path: %w",
					index,
					err,
				)
			}
			if previousPath == path {
				return nil, nil, fmt.Errorf("moved virtual file %q has the same path", file.Path)
			}
			if err := addFinalMaterializationFile(finalFiles, path, file); err != nil {
				return nil, nil, err
			}
			sourcePaths[previousPath] = struct{}{}

		default:
			return nil, nil, fmt.Errorf(
				"virtual file %q has unsupported status %q",
				file.Path,
				file.Status,
			)
		}
	}

	return finalFiles, sourcePaths, nil
}

func addFinalMaterializationFile(
	files map[string]models.VirtualFile,
	path string,
	file models.VirtualFile,
) error {
	if _, ok := files[path]; ok {
		return fmt.Errorf("multiple virtual files produce %q", path)
	}

	files[path] = file
	return nil
}
