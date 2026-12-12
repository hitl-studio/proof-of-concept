package project

import (
	"context"
	"errors"
	"fmt"

	"poc/internal/domain/models"
)

func (uc UseCase) MaterializeNode(ctx context.Context, nodeID string) error {
	return uc.materializeChanges(ctx, nodeID, false)
}

func (uc UseCase) MaterializeSubtree(ctx context.Context, nodeID string) error {
	return uc.materializeChanges(ctx, nodeID, true)
}

func (uc UseCase) materializeChanges(
	ctx context.Context,
	nodeID string,
	includeSubtree bool,
) error {
	// 0. Build the virtual tree for the requested semantic scope.
	virtualTreeUseCase := uc.Container.MakeGetVirtualTreeUseCase()
	virtualTree := models.VirtualTree{}
	var err error

	if includeSubtree {
		virtualTree, err = virtualTreeUseCase.GetForSubtree(ctx, nodeID)
	} else {
		virtualTree, err = virtualTreeUseCase.GetForNode(ctx, nodeID)
	}
	if err != nil {
		return fmt.Errorf("get virtual tree for semantic node %q: %w", nodeID, err)
	}

	// 1. Resolve the project service that owns filesystem materialization.
	projectService, err := uc.Container.MakeProjectService()
	if err != nil {
		return fmt.Errorf("make project service: %w", err)
	}

	// 2. Prepare snapshots and backups for every affected project path.
	if err := projectService.PrepareVirtualTree(ctx, virtualTree); err != nil {
		return fmt.Errorf("prepare virtual tree materialization: %w", err)
	}

	// 3. Define recovery for every failure after successful preparation.
	rollback := func(operationErr error) error {
		rollbackErr := projectService.RollbackVirtualTree(ctx, virtualTree)
		if rollbackErr != nil {
			rollbackErr = fmt.Errorf("rollback virtual tree materialization: %w", rollbackErr)
		}

		return errors.Join(operationErr, rollbackErr)
	}

	// 4. Install the prepared virtual files in the project.
	if err := projectService.ApplyVirtualTree(ctx, virtualTree); err != nil {
		return rollback(fmt.Errorf("apply virtual tree materialization: %w", err))
	}

	// 5. Remove successfully materialized changes from the semantic graph.
	graphService := uc.Container.MakeSemanticGraphService()

	if includeSubtree {
		err = graphService.RemoveMaterializedSubtreeChanges(ctx, nodeID)
	} else {
		err = graphService.RemoveMaterializedNodeChanges(ctx, nodeID)
	}
	if err != nil {
		return rollback(fmt.Errorf("update materialized semantic changes: %w", err))
	}

	// 6. Remove snapshots and backups after both states are committed.
	if err := projectService.FinalizeVirtualTree(ctx, virtualTree); err != nil {
		return fmt.Errorf("finalize virtual tree materialization: %w", err)
	}

	return nil
}
