package graph

import (
	"context"
	"fmt"
	"slices"

	"poc/internal/domain/models"
)

func (s *Service) RemoveMaterializedNodeChanges(
	ctx context.Context,
	nodeID string,
) error {
	return s.removeMaterializedChanges(ctx, nodeID, false)
}

func (s *Service) RemoveMaterializedSubtreeChanges(
	ctx context.Context,
	nodeID string,
) error {
	return s.removeMaterializedChanges(ctx, nodeID, true)
}

func (s *Service) removeMaterializedChanges(
	ctx context.Context,
	nodeID string,
	includeSubtree bool,
) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	repository := s.Container.MakeSemanticGraphRepository()
	graph, err := repository.GetGraph(ctx)
	if err != nil {
		return fmt.Errorf("get semantic graph: %w", err)
	}

	nodeIndexes, err := createIndex(graph)
	if err != nil {
		return err
	}
	if _, exists := nodeIndexes[nodeID]; !exists {
		return fmt.Errorf("semantic node %q not found", nodeID)
	}

	scopeNodeIDs := map[string]struct{}{nodeID: {}}
	if includeSubtree {
		scopeNodeIDs = make(map[string]struct{})
		visiting := make(map[string]bool)

		var visit func(string) error
		visit = func(currentNodeID string) error {
			if visiting[currentNodeID] {
				return fmt.Errorf(
					"semantic graph contains a cycle at node %q",
					currentNodeID,
				)
			}
			if _, visited := scopeNodeIDs[currentNodeID]; visited {
				return nil
			}

			visiting[currentNodeID] = true
			scopeNodeIDs[currentNodeID] = struct{}{}
			node := graph.Nodes[nodeIndexes[currentNodeID]]

			for _, childID := range node.ChildrenIDs {
				child := graph.Nodes[nodeIndexes[childID]]
				if slices.Contains(child.States, models.SemanticNodeStateDetached) {
					continue
				}

				if err := visit(childID); err != nil {
					return err
				}
			}

			visiting[currentNodeID] = false
			return nil
		}

		if err := visit(nodeID); err != nil {
			return err
		}
	}

	changeIDs := make([]string, 0)
	for _, node := range graph.Nodes {
		if _, belongsToScope := scopeNodeIDs[node.ID]; !belongsToScope {
			continue
		}

		for _, change := range node.Changes {
			if change.Error == "" {
				changeIDs = append(changeIDs, change.ID)
			}
		}
	}

	if len(changeIDs) == 0 {
		return nil
	}

	if err := repository.DeleteChanges(ctx, changeIDs); err != nil {
		return fmt.Errorf("remove materialized semantic changes: %w", err)
	}

	return s.publishWorkspace()
}
