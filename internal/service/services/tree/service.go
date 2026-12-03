package tree

import (
	"context"
	"fmt"

	"poc/internal/core/fs"
	"poc/internal/domain/models"
	"poc/internal/domain/repositories"
)

type Container interface {
	MakeFileManager() *fs.Manager
	MakeSemanticGraphRepository() repositories.SemanticGraph
}

type Service struct {
	Container Container
}

func (s Service) BuildForNode(
	ctx context.Context,
	nodeID string,
) (models.VirtualTree, error) {

	node, err := s.Container.MakeSemanticGraphRepository().GetNode(ctx, nodeID)
	if err != nil {
		return models.VirtualTree{}, fmt.Errorf("get semantic node %q: %w", nodeID, err)
	}

	return s.build(ctx, []models.SemanticNode{node})
}

func (s Service) BuildForSubtree(
	ctx context.Context,
	nodeID string,
) (models.VirtualTree, error) {

	graph, err := s.Container.MakeSemanticGraphRepository().GetGraph(ctx)
	if err != nil {
		return models.VirtualTree{}, fmt.Errorf("get semantic graph: %w", err)
	}

	nodes, err := collectSubtree(graph, nodeID)
	if err != nil {
		return models.VirtualTree{}, fmt.Errorf("collect semantic subtree: %w", err)
	}

	return s.build(ctx, nodes)
}
