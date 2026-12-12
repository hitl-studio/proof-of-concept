package project

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"poc/internal/domain/models"
	"slices"
)

func (s Service) RollbackVirtualTree(
	ctx context.Context,
	tree models.VirtualTree,
) error {
	_ = ctx

	finalFiles, sourcePaths, err := s.indexVirtualTree(tree)
	if err != nil {
		return fmt.Errorf("index virtual tree: %w", err)
	}

	affectedPaths := mergeMaterializationPaths(finalFiles, sourcePaths)
	fileManager := s.container.MakeFileManager()
	errorsToJoin := make([]error, 0)

	for _, path := range slices.Sorted(maps.Keys(affectedPaths)) {
		backup := path + materializationBackupSuffix
		_, backupExists, infoErr := linkPathInfo(backup)
		if infoErr != nil {
			errorsToJoin = append(
				errorsToJoin,
				fmt.Errorf("inspect backup %q: %w", backup, infoErr),
			)
			continue
		}

		if backupExists {
			if err := fileManager.Move(backup, path); err != nil {
				errorsToJoin = append(
					errorsToJoin,
					fmt.Errorf("restore backup %q: %w", backup, err),
				)
			}
			continue
		}

		if _, isFinalPath := finalFiles[path]; isFinalPath {
			if err := fileManager.RemovePaths(path); err != nil {
				errorsToJoin = append(
					errorsToJoin,
					fmt.Errorf("remove added file %q: %w", path, err),
				)
			}
		}
	}

	for _, path := range slices.Sorted(maps.Keys(finalFiles)) {
		if err := fileManager.RemovePaths(path + materializationSnapshotSuffix); err != nil {
			errorsToJoin = append(
				errorsToJoin,
				fmt.Errorf("remove snapshot for %q: %w", path, err),
			)
		}
	}

	return errors.Join(errorsToJoin...)
}
