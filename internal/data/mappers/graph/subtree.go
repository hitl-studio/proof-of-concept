package graph

import (
	"fmt"

	"github.com/google/uuid"

	data "poc/internal/data/models"
	domain "poc/internal/domain/models"
)

func (m Mapper) MapSubtree(input data.SemanticSubtree) (domain.SemanticGraph, error) {
	nodes, err := m.mapSubtree(input)
	if err != nil {
		return domain.SemanticGraph{}, err
	}

	return domain.SemanticGraph{
		RootID: nodes[0].ID,
		Nodes:  nodes,
	}, nil
}

func (m Mapper) MapSubtrees(inputs []data.SemanticSubtree) ([]domain.SemanticGraph, error) {
	graphs := make([]domain.SemanticGraph, 0, len(inputs))
	for index, input := range inputs {
		graph, err := m.MapSubtree(input)
		if err != nil {
			return nil, fmt.Errorf("map semantic subtree %d: %w", index, err)
		}
		graphs = append(graphs, graph)
	}

	return graphs, nil
}

func (m Mapper) mapSubtree(input data.SemanticSubtree) ([]domain.SemanticNode, error) {
	if input.Type == "" {
		return nil, fmt.Errorf("semantic node type is empty")
	}

	changes, err := m.mapChanges(input.Changes)
	if err != nil {
		return nil, err
	}

	node := domain.SemanticNode{
		ID:      uuid.NewString(),
		Type:    input.Type,
		Changes: changes,
	}
	nodes := []domain.SemanticNode{node}

	for index, child := range input.Children {
		childNodes, err := m.mapSubtree(child)
		if err != nil {
			return nil, fmt.Errorf("map child %d of semantic node %q: %w", index, input.Type, err)
		}

		nodes[0].ChildrenIDs = append(nodes[0].ChildrenIDs, childNodes[0].ID)
		nodes = append(nodes, childNodes...)
	}

	return nodes, nil
}
