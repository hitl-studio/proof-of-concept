package tree

import (
	"fmt"
	"poc/internal/domain/models"
)

func collectSubtree(
	graph models.SemanticGraph,
	nodeID string,
) ([]models.SemanticNode, error) {

	nodesByID := make(map[string]models.SemanticNode, len(graph.Nodes))
	for _, node := range graph.Nodes {
		if _, exists := nodesByID[node.ID]; exists {
			return nil, fmt.Errorf("semantic node %q occurs more than once", node.ID)
		}
		nodesByID[node.ID] = node
	}

	if _, exists := nodesByID[nodeID]; !exists {
		return nil, fmt.Errorf("semantic node %q not found", nodeID)
	}

	result := make([]models.SemanticNode, 0)
	visiting := make(map[string]bool)
	visited := make(map[string]bool)

	var visit func(string) error
	visit = func(currentNodeID string) error {
		if visiting[currentNodeID] {
			return fmt.Errorf("semantic graph contains a cycle at node %q", currentNodeID)
		}
		if visited[currentNodeID] {
			return nil
		}

		node, exists := nodesByID[currentNodeID]
		if !exists {
			return fmt.Errorf("semantic node %q not found", currentNodeID)
		}

		visiting[currentNodeID] = true
		result = append(result, node)

		for _, childID := range node.ChildrenIDs {
			child, exists := nodesByID[childID]
			if !exists {
				return fmt.Errorf(
					"semantic node %q references missing child %q",
					node.ID,
					childID,
				)
			}
			if hasNodeState(child, models.SemanticNodeStateDetached) {
				continue
			}

			if err := visit(childID); err != nil {
				return err
			}
		}

		visiting[currentNodeID] = false
		visited[currentNodeID] = true
		return nil
	}

	if err := visit(nodeID); err != nil {
		return nil, err
	}

	return result, nil
}

func hasNodeState(node models.SemanticNode, state models.SemanticNodeStateType) bool {
	for _, nodeState := range node.States {
		if nodeState == state {
			return true
		}
	}

	return false
}
