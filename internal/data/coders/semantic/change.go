package semantic

import (
	"fmt"
	"strconv"

	"poc/internal/data/entities"
	"poc/internal/domain/models"
)

func encodeChange(
	semanticNodeID string,
	change models.Change,
	position int,
) (entities.Graph, error) {
	if change.Operation == nil {
		return entities.Graph{}, fmt.Errorf("change %q has no file operation", change.ID)
	}

	graph := entities.Graph{
		Nodes: []entities.Node{
			{
				ID:   change.ID,
				Kind: string(change.Operation.Kind()),
			},
		},
		Attributes: []entities.Attribute{
			newAttribute(
				change.ID,
				models.SemanticAttributeKeyRevision,
				strconv.FormatUint(change.Revision, 10),
				0,
			),
		},
		Relations: []entities.Relation{
			newRelation(
				semanticNodeID,
				change.ID,
				models.SemanticRelationKindChange,
				position,
			),
		},
	}

	if change.Error != "" {
		graph.Attributes = append(
			graph.Attributes,
			newAttribute(change.ID, models.SemanticAttributeKeyError, change.Error, 0),
		)
	}

	switch operation := change.Operation.(type) {
	case models.AddFileOperation:
		graph.Attributes = append(
			graph.Attributes,
			newAttribute(change.ID, models.SemanticAttributeKeyPath, operation.Path, 0),
			newAttribute(change.ID, models.SemanticAttributeKeyContent, operation.Content, 0),
		)

	case models.UpdateFileOperation:
		graph.Attributes = append(
			graph.Attributes,
			newAttribute(change.ID, models.SemanticAttributeKeyPath, operation.Path, 0),
		)

		for chunkPosition, chunk := range operation.Chunks {
			chunkGraph := encodeChunk(change.ID, chunk, chunkPosition)
			appendGraph(&graph, chunkGraph)
		}

	case models.DeleteFileOperation:
		graph.Attributes = append(
			graph.Attributes,
			newAttribute(change.ID, models.SemanticAttributeKeyPath, operation.Path, 0),
		)

	case models.MoveFileOperation:
		graph.Attributes = append(
			graph.Attributes,
			newAttribute(
				change.ID,
				models.SemanticAttributeKeySourcePath,
				operation.SourcePath,
				0,
			),
			newAttribute(
				change.ID,
				models.SemanticAttributeKeyDestinationPath,
				operation.DestinationPath,
				0,
			),
		)

	default:
		return entities.Graph{}, fmt.Errorf(
			"change %q has unsupported file operation %T",
			change.ID,
			change.Operation,
		)
	}

	return graph, nil
}

func decodeChange(changeID string, index graphIndex) (models.Change, error) {
	persistedChange, ok := index.nodes[changeID]
	if !ok {
		return models.Change{}, fmt.Errorf("change node %q not found", changeID)
	}

	revisionValue, err := requiredAttribute(
		index.attributes[changeID],
		models.SemanticAttributeKeyRevision,
	)
	if err != nil {
		return models.Change{}, fmt.Errorf("decode change %q: %w", changeID, err)
	}
	revision, err := strconv.ParseUint(revisionValue, 10, 64)
	if err != nil {
		return models.Change{}, fmt.Errorf("decode change %q revision: %w", changeID, err)
	}

	change := models.Change{
		ID:       changeID,
		Revision: revision,
		Error: optionalAttribute(
			index.attributes[changeID],
			models.SemanticAttributeKeyError,
		),
	}

	operationKind := models.FileOperationKind(persistedChange.Kind)
	switch operationKind {
	case models.FileOperationKindAdd:
		path, err := requiredAttribute(
			index.attributes[changeID],
			models.SemanticAttributeKeyPath,
		)
		if err != nil {
			return models.Change{}, fmt.Errorf("decode add operation %q: %w", changeID, err)
		}
		content, err := requiredAttribute(
			index.attributes[changeID],
			models.SemanticAttributeKeyContent,
		)
		if err != nil {
			return models.Change{}, fmt.Errorf("decode add operation %q: %w", changeID, err)
		}
		change.Operation = models.AddFileOperation{Path: path, Content: content}

	case models.FileOperationKindUpdate:
		path, err := requiredAttribute(
			index.attributes[changeID],
			models.SemanticAttributeKeyPath,
		)
		if err != nil {
			return models.Change{}, fmt.Errorf("decode update operation %q: %w", changeID, err)
		}

		operation := models.UpdateFileOperation{Path: path}
		for _, relation := range sortedRelations(
			index.relations[changeID],
			models.SemanticRelationKindChunk,
		) {
			chunk, err := decodeChunk(relation.DestinationID, index)
			if err != nil {
				return models.Change{}, err
			}
			operation.Chunks = append(operation.Chunks, chunk)
		}
		change.Operation = operation

	case models.FileOperationKindDelete:
		path, err := requiredAttribute(
			index.attributes[changeID],
			models.SemanticAttributeKeyPath,
		)
		if err != nil {
			return models.Change{}, fmt.Errorf("decode delete operation %q: %w", changeID, err)
		}
		change.Operation = models.DeleteFileOperation{Path: path}

	case models.FileOperationKindMove:
		sourcePath, err := requiredAttribute(
			index.attributes[changeID],
			models.SemanticAttributeKeySourcePath,
		)
		if err != nil {
			return models.Change{}, fmt.Errorf("decode move operation %q: %w", changeID, err)
		}
		destinationPath, err := requiredAttribute(
			index.attributes[changeID],
			models.SemanticAttributeKeyDestinationPath,
		)
		if err != nil {
			return models.Change{}, fmt.Errorf("decode move operation %q: %w", changeID, err)
		}
		change.Operation = models.MoveFileOperation{
			SourcePath:      sourcePath,
			DestinationPath: destinationPath,
		}

	default:
		return models.Change{}, fmt.Errorf(
			"change %q has unsupported kind %q",
			changeID,
			persistedChange.Kind,
		)
	}

	return change, nil
}
