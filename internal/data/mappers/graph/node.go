package graph

import (
	"fmt"

	data "poc/internal/data/models"
	domain "poc/internal/domain/models"
)

func (m Mapper) MapNodeContents(
	inputs []data.SemanticNodeContent,
) ([]domain.SemanticNode, error) {

	nodes := make([]domain.SemanticNode, 0, len(inputs))
	for index, input := range inputs {
		if input.NodeID == "" {
			return nil, fmt.Errorf("semantic node content %d has empty node ID", index)
		}
		if input.Type == "" {
			return nil, fmt.Errorf("semantic node %q type is empty", input.NodeID)
		}

		changes, err := m.mapChanges(input.Changes)
		if err != nil {
			return nil, fmt.Errorf("map semantic node %q contents: %w", input.NodeID, err)
		}

		nodes = append(nodes, domain.SemanticNode{
			ID:      input.NodeID,
			Type:    input.Type,
			Changes: changes,
		})
	}

	return nodes, nil
}
