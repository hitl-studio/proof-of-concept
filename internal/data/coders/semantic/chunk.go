package semantic

import (
	"fmt"
	"strconv"

	"github.com/google/uuid"

	"poc/internal/data/entities"
	"poc/internal/domain/models"
)

func encodeChunk(
	changeID string,
	chunk models.FileUpdateChunk,
	position int,
) entities.Graph {
	chunkID := uuid.NewString()
	graph := entities.Graph{
		Nodes: []entities.Node{
			{
				ID:   chunkID,
				Kind: string(models.SemanticNodeKindUpdateChunk),
			},
		},
		Attributes: []entities.Attribute{
			newAttribute(chunkID, models.SemanticAttributeKeyAnchor, chunk.Anchor, 0),
			newAttribute(
				chunkID,
				models.SemanticAttributeKeyAtEndOfFile,
				strconv.FormatBool(chunk.AtEndOfFile),
				0,
			),
		},
		Relations: []entities.Relation{
			newRelation(changeID, chunkID, models.SemanticRelationKindChunk, position),
		},
	}

	for linePosition, line := range chunk.OldLines {
		graph.Attributes = append(
			graph.Attributes,
			newAttribute(chunkID, models.SemanticAttributeKeyOldLine, line, linePosition),
		)
	}

	for linePosition, line := range chunk.NewLines {
		graph.Attributes = append(
			graph.Attributes,
			newAttribute(chunkID, models.SemanticAttributeKeyNewLine, line, linePosition),
		)
	}

	return graph
}

func decodeChunk(chunkID string, index graphIndex) (models.FileUpdateChunk, error) {
	persistedChunk, ok := index.nodes[chunkID]
	if !ok {
		return models.FileUpdateChunk{}, fmt.Errorf("update chunk node %q not found", chunkID)
	}
	if persistedChunk.Kind != string(models.SemanticNodeKindUpdateChunk) {
		return models.FileUpdateChunk{}, fmt.Errorf(
			"node %q has kind %q instead of %q",
			chunkID,
			persistedChunk.Kind,
			models.SemanticNodeKindUpdateChunk,
		)
	}

	anchor, err := requiredAttribute(
		index.attributes[chunkID],
		models.SemanticAttributeKeyAnchor,
	)
	if err != nil {
		return models.FileUpdateChunk{}, fmt.Errorf("decode update chunk %q: %w", chunkID, err)
	}
	atEndOfFileValue, err := requiredAttribute(
		index.attributes[chunkID],
		models.SemanticAttributeKeyAtEndOfFile,
	)
	if err != nil {
		return models.FileUpdateChunk{}, fmt.Errorf("decode update chunk %q: %w", chunkID, err)
	}
	atEndOfFile, err := strconv.ParseBool(atEndOfFileValue)
	if err != nil {
		return models.FileUpdateChunk{}, fmt.Errorf(
			"decode update chunk %q at_end_of_file: %w",
			chunkID,
			err,
		)
	}

	chunk := models.FileUpdateChunk{
		Anchor:      anchor,
		AtEndOfFile: atEndOfFile,
	}

	for _, attribute := range sortedAttributes(
		index.attributes[chunkID],
		models.SemanticAttributeKeyOldLine,
	) {
		chunk.OldLines = append(chunk.OldLines, attribute.Value)
	}
	for _, attribute := range sortedAttributes(
		index.attributes[chunkID],
		models.SemanticAttributeKeyNewLine,
	) {
		chunk.NewLines = append(chunk.NewLines, attribute.Value)
	}

	return chunk, nil
}
