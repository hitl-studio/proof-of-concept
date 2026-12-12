package project

import (
	"context"
	"fmt"
	"maps"
	"poc/internal/domain/models"
	"slices"
)

func (s Service) ApplyVirtualTree(
	ctx context.Context,
	tree models.VirtualTree,
) error {
	finalFiles, sourcePaths, err := s.indexVirtualTree(tree)
	if err != nil {
		return fmt.Errorf("index virtual tree: %w", err)
	}

	if err := s.validatePreparedMaterialization(
		ctx,
		finalFiles,
		sourcePaths,
	); err != nil {
		return fmt.Errorf("validate prepared materialization: %w", err)
	}

	fileManager := s.container.MakeFileManager()
	for _, path := range slices.Sorted(maps.Keys(finalFiles)) {
		if err := ctx.Err(); err != nil {
			return err
		}

		if err := fileManager.Move(path+materializationSnapshotSuffix, path); err != nil {
			return fmt.Errorf("install snapshot at %q: %w", path, err)
		}
	}

	for _, path := range slices.Sorted(maps.Keys(sourcePaths)) {
		if _, remains := finalFiles[path]; remains {
			continue
		}
		if err := ctx.Err(); err != nil {
			return err
		}

		if err := fileManager.Remove(path); err != nil {
			return fmt.Errorf("remove obsolete file %q: %w", path, err)
		}
	}

	return nil
}

func (s Service) validatePreparedMaterialization(
	ctx context.Context,
	finalFiles map[string]models.VirtualFile,
	sourcePaths map[string]struct{},
) error {
	for _, path := range slices.Sorted(maps.Keys(finalFiles)) {
		if err := ctx.Err(); err != nil {
			return err
		}

		snapshot := path + materializationSnapshotSuffix
		info, exists, err := linkPathInfo(snapshot)
		if err != nil {
			return fmt.Errorf("inspect snapshot %q: %w", snapshot, err)
		}
		if !exists {
			return fmt.Errorf("snapshot %q does not exist", snapshot)
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("snapshot %q is not a regular file", snapshot)
		}
	}

	affectedPaths := mergeMaterializationPaths(finalFiles, sourcePaths)
	for _, path := range slices.Sorted(maps.Keys(affectedPaths)) {
		if err := ctx.Err(); err != nil {
			return err
		}

		canonicalInfo, canonicalExists, err := linkPathInfo(path)
		if err != nil {
			return fmt.Errorf("inspect canonical file %q: %w", path, err)
		}
		if canonicalExists && !canonicalInfo.Mode().IsRegular() {
			return fmt.Errorf("canonical path %q is not a regular file", path)
		}

		backup := path + materializationBackupSuffix
		backupInfo, backupExists, err := linkPathInfo(backup)
		if err != nil {
			return fmt.Errorf("inspect backup %q: %w", backup, err)
		}
		if backupExists && !backupInfo.Mode().IsRegular() {
			return fmt.Errorf("backup %q is not a regular file", backup)
		}

		if canonicalExists != backupExists {
			return fmt.Errorf(
				"canonical file %q and its backup must either both exist or both be absent",
				path,
			)
		}

		if _, isSourcePath := sourcePaths[path]; isSourcePath && !canonicalExists {
			return fmt.Errorf("prepared source file %q does not exist", path)
		}

		if file, isFinalPath := finalFiles[path]; isFinalPath &&
			file.Status == models.VirtualFileStatusAdded {
			if _, replacesSource := sourcePaths[path]; !replacesSource && canonicalExists {
				return fmt.Errorf("added file %q appeared after preparation", file.Path)
			}
		}
	}

	return nil
}
