package graph

import (
	"context"
	"fmt"
	"slices"

	"poc/internal/domain/models"
)

func (s *Service) AddNodeState(
	ctx context.Context,
	nodeID string,
	state models.SemanticNodeStateType,
) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if err := s.Container.
		MakeSemanticGraphRepository().
		SaveNodeState(ctx, nodeID, state); err != nil {
		return fmt.Errorf("add semantic node %q state %q: %w", nodeID, state, err)
	}

	return s.publishWorkspace()
}

func (s *Service) RemoveNodeState(
	ctx context.Context,
	nodeID string,
	state models.SemanticNodeStateType,
) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if err := s.Container.
		MakeSemanticGraphRepository().
		DeleteNodeState(ctx, nodeID, state); err != nil {
		return fmt.Errorf("remove semantic node %q state %q: %w", nodeID, state, err)
	}

	return s.publishWorkspace()
}

func (s *Service) SetExclusiveNodeState(
	ctx context.Context,
	nodeID string,
	state models.SemanticNodeStateType,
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

	updatedNodes := make([]models.SemanticNode, 0)
	for index := range graph.Nodes {
		stateChanged := false
		if graph.Nodes[index].ID == nodeID {
			stateChanged = addNodeState(&graph.Nodes[index], state)
		} else {
			stateChanged = removeNodeState(&graph.Nodes[index], state)
		}

		if stateChanged {
			updatedNodes = append(updatedNodes, graph.Nodes[index])
		}
	}

	if len(updatedNodes) == 0 {
		return nil
	}

	if err := repository.SaveNodes(ctx, updatedNodes); err != nil {
		return fmt.Errorf("save exclusive semantic node state %q: %w", state, err)
	}

	return s.publishWorkspace()
}

func (s *Service) HasEffectiveNodeState(
	ctx context.Context,
	nodeID string,
	state models.SemanticNodeStateType,
) (bool, error) {

	graph, err := s.Container.MakeSemanticGraphRepository().GetGraph(ctx)
	if err != nil {
		return false, fmt.Errorf("get semantic graph: %w", err)
	}

	nodeIndex, err := createIndex(graph)
	if err != nil {
		return false, err
	}
	if _, exists := nodeIndex[nodeID]; !exists {
		return false, fmt.Errorf("semantic node %q not found", nodeID)
	}

	parentsByNodeID := make(map[string][]string, len(graph.Nodes))
	for _, node := range graph.Nodes {
		for _, childID := range node.ChildrenIDs {
			parentsByNodeID[childID] = append(parentsByNodeID[childID], node.ID)
		}
	}

	visited := make(map[string]struct{})
	pending := []string{nodeID}
	for len(pending) > 0 {
		last := len(pending) - 1
		currentNodeID := pending[last]
		pending = pending[:last]

		if _, seen := visited[currentNodeID]; seen {
			continue
		}
		visited[currentNodeID] = struct{}{}

		if slices.Contains(graph.Nodes[nodeIndex[currentNodeID]].States, state) {
			return true, nil
		}

		pending = append(pending, parentsByNodeID[currentNodeID]...)
	}

	return false, nil
}

func (s *Service) DetachSubtree(ctx context.Context, nodeID string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	repository := s.Container.MakeSemanticGraphRepository()
	graph, err := repository.GetGraph(ctx)
	if err != nil {
		return fmt.Errorf("get semantic graph: %w", err)
	}

	nodeIndex, err := createIndex(graph)
	if err != nil {
		return err
	}
	if _, exists := nodeIndex[nodeID]; !exists {
		return fmt.Errorf("semantic node %q not found", nodeID)
	}

	subtreeNodeIDs := make(map[string]struct{})
	pending := []string{nodeID}
	for len(pending) > 0 {
		last := len(pending) - 1
		currentNodeID := pending[last]
		pending = pending[:last]

		if _, visited := subtreeNodeIDs[currentNodeID]; visited {
			continue
		}
		subtreeNodeIDs[currentNodeID] = struct{}{}
		pending = append(
			pending,
			graph.Nodes[nodeIndex[currentNodeID]].ChildrenIDs...,
		)
	}

	updatedNodes := make([]models.SemanticNode, 0)
	for index := range graph.Nodes {
		nodeUpdated := false
		if graph.Nodes[index].ID == nodeID {
			nodeUpdated = addNodeState(
				&graph.Nodes[index],
				models.SemanticNodeStateDetached,
			)
		}

		if _, belongsToSubtree := subtreeNodeIDs[graph.Nodes[index].ID]; belongsToSubtree {
			nodeUpdated = removeNodeState(
				&graph.Nodes[index],
				models.SemanticNodeStateCheckedOut,
			) || nodeUpdated
		}

		if nodeUpdated {
			updatedNodes = append(updatedNodes, graph.Nodes[index])
		}
	}

	if len(updatedNodes) == 0 {
		return nil
	}

	if err := repository.SaveNodes(ctx, updatedNodes); err != nil {
		return fmt.Errorf("detach semantic subtree: %w", err)
	}

	return s.publishWorkspace()
}

func createIndex(graph models.SemanticGraph) (map[string]int, error) {
	indexes := make(map[string]int, len(graph.Nodes))
	for index, node := range graph.Nodes {
		if _, exists := indexes[node.ID]; exists {
			return nil, fmt.Errorf("semantic node %q occurs more than once", node.ID)
		}
		indexes[node.ID] = index
	}

	for _, node := range graph.Nodes {
		for _, childID := range node.ChildrenIDs {
			if _, exists := indexes[childID]; !exists {
				return nil, fmt.Errorf(
					"semantic node %q references missing child %q",
					node.ID,
					childID,
				)
			}
		}
	}

	return indexes, nil
}

func addNodeState(
	node *models.SemanticNode,
	state models.SemanticNodeStateType,
) bool {
	if slices.Contains(node.States, state) {
		return false
	}

	node.States = append(node.States, state)
	return true
}

func removeNodeState(
	node *models.SemanticNode,
	state models.SemanticNodeStateType,
) bool {
	if !slices.Contains(node.States, state) {
		return false
	}

	node.States = slices.DeleteFunc(
		node.States,
		func(nodeState models.SemanticNodeStateType) bool {
			return nodeState == state
		},
	)
	return true
}
