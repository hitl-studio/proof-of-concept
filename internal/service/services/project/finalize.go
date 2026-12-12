package project

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"poc/internal/domain/models"
	"slices"
)

func (s Service) FinalizeVirtualTree(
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

	for _, path := range slices.Sorted(maps.Keys(finalFiles)) {
		if err := fileManager.RemovePaths(path + materializationSnapshotSuffix); err != nil {
			errorsToJoin = append(
				errorsToJoin,
				fmt.Errorf("remove snapshot for %q: %w", path, err),
			)
		}
	}

	for _, path := range slices.Sorted(maps.Keys(affectedPaths)) {
		if err := fileManager.RemovePaths(path + materializationBackupSuffix); err != nil {
			errorsToJoin = append(
				errorsToJoin,
				fmt.Errorf("remove backup for %q: %w", path, err),
			)
		}
	}

	return errors.Join(errorsToJoin...)
}
