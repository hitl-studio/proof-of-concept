package graph

import (
	"context"
	"fmt"

	"poc/internal/domain/models"
)

func (uc UseCase) Select(ctx context.Context, nodeID string) error {
	return uc.Container.MakeSemanticGraphService().SetExclusiveNodeState(
		ctx,
		nodeID,
		models.SemanticNodeStateSelected,
	)
}

func (uc UseCase) Checkout(ctx context.Context, nodeID string) error {
	service := uc.Container.MakeSemanticGraphService()
	detached, err := service.HasEffectiveNodeState(
		ctx,
		nodeID,
		models.SemanticNodeStateDetached,
	)
	if err != nil {
		return fmt.Errorf("check detached semantic node state: %w", err)
	}
	if detached {
		return fmt.Errorf("checkout semantic node %q: node is detached", nodeID)
	}

	return service.SetExclusiveNodeState(
		ctx,
		nodeID,
		models.SemanticNodeStateCheckedOut,
	)
}

func (uc UseCase) Focus(ctx context.Context, nodeID string) error {
	return uc.Container.MakeSemanticGraphService().SetExclusiveNodeState(
		ctx,
		nodeID,
		models.SemanticNodeStateFocused,
	)
}

func (uc UseCase) Unfocus(ctx context.Context, nodeID string) error {
	return uc.Container.MakeSemanticGraphRepository().DeleteNodeState(
		ctx,
		nodeID,
		models.SemanticNodeStateFocused,
	)
}

func (uc UseCase) Expand(ctx context.Context, nodeID string) error {
	return uc.Container.MakeSemanticGraphRepository().SaveNodeState(
		ctx,
		nodeID,
		models.SemanticNodeStateExpanded,
	)
}

func (uc UseCase) Collapse(ctx context.Context, nodeID string) error {
	return uc.Container.MakeSemanticGraphRepository().DeleteNodeState(
		ctx,
		nodeID,
		models.SemanticNodeStateExpanded,
	)
}

func (uc UseCase) Detach(ctx context.Context, nodeID string) error {
	return uc.Container.MakeSemanticGraphService().DetachSubtree(ctx, nodeID)
}

func (uc UseCase) Attach(ctx context.Context, nodeID string) error {
	return uc.Container.MakeSemanticGraphRepository().DeleteNodeState(
		ctx,
		nodeID,
		models.SemanticNodeStateDetached,
	)
}

func (uc UseCase) Freeze(ctx context.Context, nodeID string) error {
	return uc.Container.MakeSemanticGraphRepository().SaveNodeState(
		ctx,
		nodeID,
		models.SemanticNodeStateFrozen,
	)
}

func (uc UseCase) Unfreeze(ctx context.Context, nodeID string) error {
	return uc.Container.MakeSemanticGraphRepository().DeleteNodeState(
		ctx,
		nodeID,
		models.SemanticNodeStateFrozen,
	)
}
