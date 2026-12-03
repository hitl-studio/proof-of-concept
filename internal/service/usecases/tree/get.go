package tree

import (
	"context"
	"poc/internal/domain/models"
)

func (uc UseCase) GetForNode(ctx context.Context, nodeID string) (models.VirtualTree, error) {
	return uc.Container.MakeVirtualTreeService().BuildForNode(ctx, nodeID)
}

func (uc UseCase) GetForSubtree(ctx context.Context, nodeID string) (models.VirtualTree, error) {
	return uc.Container.MakeVirtualTreeService().BuildForSubtree(ctx, nodeID)
}
