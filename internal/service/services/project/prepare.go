package project

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path/filepath"
	"poc/internal/domain/models"
	"slices"
)

func (s Service) PrepareVirtualTree(
	ctx context.Context,
	tree models.VirtualTree,
) (resultErr error) {
	finalFiles, sourcePaths, err := s.indexVirtualTree(tree)
	if err != nil {
		return fmt.Errorf("index virtual tree: %w", err)
	}

	affectedPaths := mergeMaterializationPaths(finalFiles, sourcePaths)
	if err := s.validateMaterializationPaths(
		ctx,
		finalFiles,
		sourcePaths,
		affectedPaths,
	); err != nil {
		return fmt.Errorf("validate virtual tree materialization: %w", err)
	}

	capacity := len(finalFiles) + len(affectedPaths)
	createdPaths := make([]string, 0, capacity)
	defer func() {
		if resultErr == nil {
			return
		}

		resultErr = errors.Join(
			resultErr,
			s.container.MakeFileManager().RemovePaths(createdPaths...),
		)
	}()

	for _, path := range slices.Sorted(maps.Keys(finalFiles)) {
		if err := ctx.Err(); err != nil {
			return err
		}

		file := finalFiles[path]
		if err := s.container.MakeFileManager().CreateDirectory(
			filepath.Dir(path),
			materializationDirectoryMode,
		); err != nil {
			return fmt.Errorf("create directory for %q: %w", file.Path, err)
		}

		permissions, err := s.materializationFilePermissions(file)
		if err != nil {
			return fmt.Errorf("get snapshot permissions for %q: %w", file.Path, err)
		}

		snapshotPath := path + materializationSnapshotSuffix
		if err := s.container.MakeFileManager().WriteFile(
			snapshotPath,
			[]byte(file.Content),
			permissions,
		); err != nil {
			return fmt.Errorf("create snapshot for %q: %w", file.Path, err)
		}
		createdPaths = append(createdPaths, snapshotPath)
	}

	for _, path := range slices.Sorted(maps.Keys(affectedPaths)) {
		if err := ctx.Err(); err != nil {
			return err
		}

		_, exists, err := linkPathInfo(path)
		if err != nil {
			return fmt.Errorf("inspect original file %q: %w", path, err)
		}
		if !exists {
			continue
		}

		backupPath := path + materializationBackupSuffix
		if err := s.container.MakeFileManager().CopyFile(path, backupPath); err != nil {
			return fmt.Errorf("create backup for %q: %w", path, err)
		}
		createdPaths = append(createdPaths, backupPath)
	}

	return nil
}

func (s Service) validateMaterializationPaths(
	ctx context.Context,
	finalFiles map[string]models.VirtualFile,
	sourcePaths map[string]struct{},
	affectedPaths map[string]struct{},
) error {
	for _, path := range slices.Sorted(maps.Keys(sourcePaths)) {
		if err := ctx.Err(); err != nil {
			return err
		}

		info, exists, err := linkPathInfo(path)
		if err != nil {
			return fmt.Errorf("inspect source file %q: %w", path, err)
		}
		if !exists {
			return fmt.Errorf("source file %q does not exist", path)
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("source path %q is not a regular file", path)
		}
	}

	for _, path := range slices.Sorted(maps.Keys(affectedPaths)) {
		if err := ctx.Err(); err != nil {
			return err
		}

		info, exists, err := linkPathInfo(path)
		if err != nil {
			return fmt.Errorf("inspect affected path %q: %w", path, err)
		}
		if exists && !info.Mode().IsRegular() {
			return fmt.Errorf("affected path %q is not a regular file", path)
		}

		if file, isFinalPath := finalFiles[path]; isFinalPath &&
			file.Status == models.VirtualFileStatusAdded {
			if _, replacesSource := sourcePaths[path]; !replacesSource && exists {
				return fmt.Errorf("added file %q already exists", file.Path)
			}
		}
	}

	canonicalPaths := affectedPaths
	helperPaths := make(map[string]string)
	reserveHelper := func(helper string, owner string) error {
		if _, collides := canonicalPaths[helper]; collides {
			return fmt.Errorf(
				"materialization helper %q conflicts with a canonical project path",
				helper,
			)
		}
		if previousOwner, exists := helperPaths[helper]; exists {
			return fmt.Errorf(
				"materialization helper %q is shared by %q and %q",
				helper,
				previousOwner,
				owner,
			)
		}

		_, exists, err := linkPathInfo(helper)
		if err != nil {
			return fmt.Errorf("inspect materialization helper %q: %w", helper, err)
		}
		if exists {
			return fmt.Errorf("materialization helper %q already exists", helper)
		}

		helperPaths[helper] = owner
		return nil
	}

	for _, path := range slices.Sorted(maps.Keys(finalFiles)) {
		if err := reserveHelper(path+materializationSnapshotSuffix, path); err != nil {
			return err
		}
	}
	for _, path := range slices.Sorted(maps.Keys(affectedPaths)) {
		if err := reserveHelper(path+materializationBackupSuffix, path); err != nil {
			return err
		}
	}

	return nil
}

func (s Service) materializationFilePermissions(
	file models.VirtualFile,
) (fs.FileMode, error) {
	switch file.Status {
	case models.VirtualFileStatusAdded:
		return materializationFileMode, nil

	case models.VirtualFileStatusModified:
		path, err := s.resolveProjectPath(file.Path)
		if err != nil {
			return 0, err
		}
		info, exists, err := linkPathInfo(path)
		if err != nil {
			return 0, err
		}
		if !exists {
			return 0, fmt.Errorf("modified file does not exist")
		}
		return info.Mode().Perm(), nil

	case models.VirtualFileStatusMoved:
		path, err := s.resolveProjectPath(file.PreviousPath)
		if err != nil {
			return 0, err
		}
		info, exists, err := linkPathInfo(path)
		if err != nil {
			return 0, err
		}
		if !exists {
			return 0, fmt.Errorf("move source file does not exist")
		}
		return info.Mode().Perm(), nil

	default:
		return 0, fmt.Errorf("status %q has no snapshot permissions", file.Status)
	}
}
