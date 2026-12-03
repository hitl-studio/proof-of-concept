package tree

import (
	"fmt"
	"poc/internal/domain/models"
)

func (s Service) applyChange(
	rootPath string,
	overlay *overlay,
	change models.Change,
) error {

	if change.Operation == nil {
		return fmt.Errorf("change %q has no file operation", change.ID)
	}

	switch operation := change.Operation.(type) {
	case models.AddFileOperation:
		return s.applyAdd(rootPath, overlay, operation)
	case *models.AddFileOperation:
		if operation == nil {
			return fmt.Errorf("change %q has an empty add operation", change.ID)
		}
		return s.applyAdd(rootPath, overlay, *operation)

	case models.UpdateFileOperation:
		return s.applyUpdate(rootPath, overlay, operation)
	case *models.UpdateFileOperation:
		if operation == nil {
			return fmt.Errorf("change %q has an empty update operation", change.ID)
		}
		return s.applyUpdate(rootPath, overlay, *operation)

	case models.DeleteFileOperation:
		return s.applyDelete(rootPath, overlay, operation)
	case *models.DeleteFileOperation:
		if operation == nil {
			return fmt.Errorf("change %q has an empty delete operation", change.ID)
		}
		return s.applyDelete(rootPath, overlay, *operation)

	case models.MoveFileOperation:
		return s.applyMove(rootPath, overlay, operation)
	case *models.MoveFileOperation:
		if operation == nil {
			return fmt.Errorf("change %q has an empty move operation", change.ID)
		}
		return s.applyMove(rootPath, overlay, *operation)

	default:
		return fmt.Errorf(
			"change %q has unsupported file operation %T",
			change.ID,
			change.Operation,
		)
	}
}

func (s Service) applyAdd(
	rootPath string,
	overlay *overlay,
	operation models.AddFileOperation,
) error {

	relativePath, absolutePath, err := resolveProjectPath(rootPath, operation.Path)
	if err != nil {
		return fmt.Errorf("resolve added file path: %w", err)
	}

	exists, err := s.fileExists(overlay, relativePath, absolutePath)
	if err != nil {
		return fmt.Errorf("check added file %q: %w", relativePath, err)
	}
	if exists {
		return fmt.Errorf("add file %q: file already exists", relativePath)
	}

	if state, known := overlay.files[relativePath]; known &&
		state != nil &&
		!state.current.exists &&
		state.base.exists &&
		state.base.path == relativePath {

		state.current = fileVersion{
			path:    relativePath,
			content: operation.Content,
			exists:  true,
		}
		return nil
	}

	overlay.files[relativePath] = &fileState{
		current: fileVersion{
			path:    relativePath,
			content: operation.Content,
			exists:  true,
		},
	}

	return nil
}

func (s Service) applyUpdate(
	rootPath string,
	overlay *overlay,
	operation models.UpdateFileOperation,
) error {

	relativePath, absolutePath, err := resolveProjectPath(rootPath, operation.Path)
	if err != nil {
		return fmt.Errorf("resolve updated file path: %w", err)
	}

	state, err := s.loadFile(overlay, relativePath, absolutePath)
	if err != nil {
		return fmt.Errorf("update file %q: %w", relativePath, err)
	}

	content, err := applyChunks(state.current.content, operation.Chunks)
	if err != nil {
		return fmt.Errorf("update file %q: %w", relativePath, err)
	}

	state.current.content = content
	return nil
}

func (s Service) applyDelete(
	rootPath string,
	overlay *overlay,
	operation models.DeleteFileOperation,
) error {

	relativePath, absolutePath, err := resolveProjectPath(rootPath, operation.Path)
	if err != nil {
		return fmt.Errorf("resolve deleted file path: %w", err)
	}

	state, err := s.loadFile(overlay, relativePath, absolutePath)
	if err != nil {
		return fmt.Errorf("delete file %q: %w", relativePath, err)
	}

	overlay.files[relativePath] = nil
	state.current = fileVersion{path: relativePath}

	if state.base.exists {
		overlay.files[state.base.path] = state
	} else {
		overlay.files[relativePath] = state
	}

	return nil
}

func (s Service) applyMove(
	rootPath string,
	overlay *overlay,
	operation models.MoveFileOperation,
) error {

	sourcePath, sourceAbsolutePath, err := resolveProjectPath(
		rootPath,
		operation.SourcePath,
	)
	if err != nil {
		return fmt.Errorf("resolve move source path: %w", err)
	}

	destinationPath, destinationAbsolutePath, err := resolveProjectPath(
		rootPath,
		operation.DestinationPath,
	)
	if err != nil {
		return fmt.Errorf("resolve move destination path: %w", err)
	}

	if sourcePath == destinationPath {
		return fmt.Errorf("move file %q: source and destination are the same", sourcePath)
	}

	state, err := s.loadFile(overlay, sourcePath, sourceAbsolutePath)
	if err != nil {
		return fmt.Errorf("move file %q: %w", sourcePath, err)
	}

	destinationExists, err := s.fileExists(
		overlay,
		destinationPath,
		destinationAbsolutePath,
	)
	if err != nil {
		return fmt.Errorf("check move destination %q: %w", destinationPath, err)
	}
	if destinationExists {
		return fmt.Errorf("move file to %q: destination already exists", destinationPath)
	}

	overlay.files[sourcePath] = nil
	state.current.path = destinationPath
	overlay.files[destinationPath] = state

	return nil
}
