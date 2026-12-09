package graph

import (
	"fmt"

	"github.com/google/uuid"

	data "poc/internal/data/models"
	domain "poc/internal/domain/models"
)

func (m Mapper) mapChanges(inputs []data.SemanticChange) ([]domain.Change, error) {
	changes := make([]domain.Change, 0, len(inputs))
	for index, input := range inputs {
		operation, err := m.mapFileOperation(input)
		if err != nil {
			return nil, fmt.Errorf("map semantic change %d: %w", index, err)
		}

		changes = append(changes, domain.Change{
			ID:        uuid.NewString(),
			Operation: operation,
		})
	}

	return changes, nil
}

func (Mapper) mapFileOperation(input data.SemanticChange) (domain.FileOperation, error) {
	switch domain.FileOperationKind(input.Kind) {
	case domain.FileOperationKindAdd:
		if input.Path == "" {
			return nil, fmt.Errorf("add operation path is empty")
		}
		return domain.AddFileOperation{
			Path:    input.Path,
			Content: input.Content,
		}, nil

	case domain.FileOperationKindUpdate:
		if input.Path == "" {
			return nil, fmt.Errorf("update operation path is empty")
		}

		chunks := make([]domain.FileUpdateChunk, 0, len(input.Chunks))
		for _, chunk := range input.Chunks {
			chunks = append(chunks, domain.FileUpdateChunk{
				Anchor:      chunk.Anchor,
				OldLines:    append([]string(nil), chunk.OldLines...),
				NewLines:    append([]string(nil), chunk.NewLines...),
				AtEndOfFile: chunk.AtEndOfFile,
			})
		}

		return domain.UpdateFileOperation{
			Path:   input.Path,
			Chunks: chunks,
		}, nil

	case domain.FileOperationKindDelete:
		if input.Path == "" {
			return nil, fmt.Errorf("delete operation path is empty")
		}
		return domain.DeleteFileOperation{Path: input.Path}, nil

	case domain.FileOperationKindMove:
		if input.SourcePath == "" {
			return nil, fmt.Errorf("move operation source path is empty")
		}
		if input.DestinationPath == "" {
			return nil, fmt.Errorf("move operation destination path is empty")
		}
		return domain.MoveFileOperation{
			SourcePath:      input.SourcePath,
			DestinationPath: input.DestinationPath,
		}, nil

	default:
		return nil, fmt.Errorf("unsupported file operation kind %q", input.Kind)
	}
}
