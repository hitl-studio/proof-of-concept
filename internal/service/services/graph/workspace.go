package graph

import (
	"context"
	"fmt"

	"poc/internal/domain/models"
)

func (s *Service) GetWorkspace(ctx context.Context) (models.SemanticGraph, error) {
	graph, err := s.Container.MakeSemanticGraphRepository().GetGraph(ctx)
	if err != nil {
		return models.SemanticGraph{}, fmt.Errorf("get semantic workspace: %w", err)
	}

	return graph, nil
}

func (s *Service) GetNode(
	ctx context.Context,
	nodeID string,
) (models.SemanticNode, error) {

	node, err := s.Container.MakeSemanticGraphRepository().GetNode(ctx, nodeID)
	if err != nil {
		return models.SemanticNode{}, fmt.Errorf("get semantic node %q: %w", nodeID, err)
	}

	return node, nil
}

func (s *Service) GetChanges(
	ctx context.Context,
	changeIDs []string,
) ([]models.Change, error) {

	graph, err := s.Container.MakeSemanticGraphRepository().GetGraph(ctx)
	if err != nil {
		return nil, fmt.Errorf("get semantic graph: %w", err)
	}

	changesByID := make(map[string]models.Change)
	for _, node := range graph.Nodes {
		for _, change := range node.Changes {
			if _, exists := changesByID[change.ID]; exists {
				return nil, fmt.Errorf("semantic change %q occurs more than once", change.ID)
			}
			changesByID[change.ID] = change
		}
	}

	changes := make([]models.Change, 0, len(changeIDs))
	for _, changeID := range changeIDs {
		change, exists := changesByID[changeID]
		if !exists {
			return nil, fmt.Errorf("semantic change %q not found", changeID)
		}
		changes = append(changes, change)
	}

	return changes, nil
}

func (s *Service) CreateWorkspace(
	ctx context.Context,
	graph models.SemanticGraph,
) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	repository := s.Container.MakeSemanticGraphRepository()
	currentGraph, err := repository.GetGraph(ctx)
	if err != nil {
		return fmt.Errorf("get semantic graph: %w", err)
	}
	if currentGraph.RootID != "" || len(currentGraph.Nodes) > 0 {
		return fmt.Errorf("semantic workspace already exists")
	}

	if graph.RootID == "" {
		return fmt.Errorf("semantic workspace root is empty")
	}
	nodeIndexes, err := createIndex(graph)
	if err != nil {
		return err
	}
	if _, exists := nodeIndexes[graph.RootID]; !exists {
		return fmt.Errorf("semantic workspace root %q not found", graph.RootID)
	}

	if err := repository.SaveGraph(ctx, graph); err != nil {
		return fmt.Errorf("save semantic workspace: %w", err)
	}

	return s.publishWorkspace()
}

func (s *Service) AppendSubtrees(
	ctx context.Context,
	parentID string,
	subtrees []models.SemanticGraph,
) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if parentID == "" {
		return fmt.Errorf("semantic parent ID is empty")
	}
	if len(subtrees) == 0 {
		return nil
	}

	repository := s.Container.MakeSemanticGraphRepository()
	graph, err := repository.GetGraph(ctx)
	if err != nil {
		return fmt.Errorf("get semantic graph: %w", err)
	}

	nodeIndexes, err := createIndex(graph)
	if err != nil {
		return err
	}
	parentIndex, exists := nodeIndexes[parentID]
	if !exists {
		return fmt.Errorf("semantic parent node %q not found", parentID)
	}

	seenNodeIDs := make(map[string]struct{}, len(graph.Nodes))
	for _, node := range graph.Nodes {
		seenNodeIDs[node.ID] = struct{}{}
	}

	parent := graph.Nodes[parentIndex]
	nodes := make([]models.SemanticNode, 1, 1+len(subtrees))
	for index, subtree := range subtrees {
		if subtree.RootID == "" {
			return fmt.Errorf("semantic subtree %d root is empty", index)
		}

		subtreeIndexes, err := createIndex(subtree)
		if err != nil {
			return fmt.Errorf("validate semantic subtree %d: %w", index, err)
		}
		if _, exists := subtreeIndexes[subtree.RootID]; !exists {
			return fmt.Errorf(
				"semantic subtree %d root %q not found",
				index,
				subtree.RootID,
			)
		}

		for _, node := range subtree.Nodes {
			if _, exists := seenNodeIDs[node.ID]; exists {
				return fmt.Errorf("semantic node %q already exists", node.ID)
			}
			seenNodeIDs[node.ID] = struct{}{}
			nodes = append(nodes, node)
		}

		parent.ChildrenIDs = append(parent.ChildrenIDs, subtree.RootID)
	}
	nodes[0] = parent

	if err := repository.SaveNodes(ctx, nodes); err != nil {
		return fmt.Errorf("append semantic subtrees: %w", err)
	}

	return s.publishWorkspace()
}

func (s *Service) ReplaceNodeContents(
	ctx context.Context,
	nodes []models.SemanticNode,
) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if len(nodes) == 0 {
		return nil
	}

	repository := s.Container.MakeSemanticGraphRepository()
	graph, err := repository.GetGraph(ctx)
	if err != nil {
		return fmt.Errorf("get semantic graph: %w", err)
	}

	nodeIndexes, err := createIndex(graph)
	if err != nil {
		return err
	}

	seenNodeIDs := make(map[string]struct{}, len(nodes))
	updatedNodes := make([]models.SemanticNode, 0, len(nodes))
	for _, node := range nodes {
		if _, exists := seenNodeIDs[node.ID]; exists {
			return fmt.Errorf("semantic node %q occurs more than once", node.ID)
		}
		seenNodeIDs[node.ID] = struct{}{}

		nodeIndex, exists := nodeIndexes[node.ID]
		if !exists {
			return fmt.Errorf("semantic node %q not found", node.ID)
		}

		updatedNode := graph.Nodes[nodeIndex]
		updatedNode.Type = node.Type
		updatedNode.Changes = node.Changes
		updatedNodes = append(updatedNodes, updatedNode)
	}

	if err := repository.SaveNodes(ctx, updatedNodes); err != nil {
		return fmt.Errorf("replace semantic node contents: %w", err)
	}

	return s.publishWorkspace()
}

func (s *Service) DeleteSubtrees(
	ctx context.Context,
	nodeIDs []string,
) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if err := s.Container.MakeSemanticGraphRepository().DeleteNodes(ctx, nodeIDs); err != nil {
		return fmt.Errorf("delete semantic subtrees: %w", err)
	}

	return s.publishWorkspace()
}
