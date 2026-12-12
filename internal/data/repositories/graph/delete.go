package graph

import (
	"context"
	"database/sql"
	"fmt"
	"slices"

	"poc/internal/data/entities"
	"poc/internal/domain/models"
)

func (r Repository) DeleteGraph(ctx context.Context) error {
	// 0. Resolve the graph storage.
	storage, err := r.Container.MakeGraphStorage(ctx)
	if err != nil {
		return fmt.Errorf("make graph storage: %w", err)
	}

	// 1. Remove the complete persisted graph in one transaction.
	if err := storage.WithinTransaction(ctx, func(transaction *sql.Tx) error {
		// 2. Delete dependent relations before attributes and nodes.
		if err := storage.DeleteAllRelations(ctx, transaction); err != nil {
			return err
		}
		if err := storage.DeleteAllAttributes(ctx, transaction); err != nil {
			return err
		}
		if err := storage.DeleteAllNodes(ctx, transaction); err != nil {
			return err
		}

		return nil
	}); err != nil {
		return fmt.Errorf("delete semantic graph: %w", err)
	}

	return nil
}

func (r Repository) DeleteNodeState(
	ctx context.Context,
	nodeID string,
	state models.SemanticNodeStateType,
) error {

	// 0. Load the complete semantic node representation.
	node, err := r.GetNode(ctx, nodeID)
	if err != nil {
		return fmt.Errorf("get semantic node %q: %w", nodeID, err)
	}

	// 1. Treat an absent state as a successful no-op.
	if !slices.Contains(node.States, state) {
		return nil
	}

	// 2. Remove every occurrence of the state without changing the remaining order.
	node.States = slices.DeleteFunc(
		node.States,
		func(nodeState models.SemanticNodeStateType) bool {
			return nodeState == state
		},
	)

	// 3. Persist the updated semantic node representation.
	if err := r.UpdateNode(ctx, node); err != nil {
		return fmt.Errorf("delete semantic node %q state %q: %w", nodeID, state, err)
	}

	return nil
}

func (r Repository) DeleteChange(ctx context.Context, changeID string) error {
	return r.DeleteChanges(ctx, []string{changeID})
}

func (r Repository) DeleteChanges(ctx context.Context, changeIDs []string) error {
	// 0. Treat an empty batch as a no-op.
	if len(changeIDs) == 0 {
		return nil
	}

	// 1. Resolve the storage and coder dependencies.
	storage, err := r.Container.MakeGraphStorage(ctx)
	if err != nil {
		return fmt.Errorf("make graph storage: %w", err)
	}

	coder := r.Container.MakeSemanticGraphCoder()

	// 2. Delete the requested changes and prune invalid nodes in one transaction.
	if err := storage.WithinTransaction(ctx, func(transaction *sql.Tx) error {
		// 3. Load and decode the complete current graph.
		persistedNodes, err := storage.GetNodes(ctx, transaction, nil)
		if err != nil {
			return err
		}
		persistedAttributes, err := storage.GetAttributes(ctx, transaction, nil)
		if err != nil {
			return err
		}
		persistedRelations, err := storage.GetRelations(ctx, transaction, nil)
		if err != nil {
			return err
		}

		domainGraph, err := coder.DecodeGraph(entities.Graph{
			Nodes:      persistedNodes,
			Attributes: persistedAttributes,
			Relations:  persistedRelations,
		})
		if err != nil {
			return fmt.Errorf("decode semantic graph: %w", err)
		}
		if len(domainGraph.Nodes) == 0 {
			return nil
		}

		// 4. Index parent relations and the changes present in the graph.
		parentsByNodeID := make(map[string][]string)
		existingChangeIDs := make(map[string]struct{})
		for _, node := range domainGraph.Nodes {
			for _, childID := range node.ChildrenIDs {
				parentsByNodeID[childID] = append(parentsByNodeID[childID], node.ID)
			}
			for _, change := range node.Changes {
				existingChangeIDs[change.ID] = struct{}{}
			}
		}

		// 5. Keep only existing, unique requested changes.
		deletedChangeIDs := make(map[string]struct{}, len(changeIDs))
		changesToDelete := make([]string, 0, len(changeIDs))
		for _, changeID := range changeIDs {
			if _, exists := existingChangeIDs[changeID]; !exists {
				continue
			}
			if _, deleted := deletedChangeIDs[changeID]; deleted {
				continue
			}

			deletedChangeIDs[changeID] = struct{}{}
			changesToDelete = append(changesToDelete, changeID)
		}
		if len(changesToDelete) == 0 {
			return nil
		}

		// 6. Mark every node that still contains or leads to a remaining change as valid.
		validNodeIDs := make(map[string]struct{})
		stack := make([]string, 0)
		for _, node := range domainGraph.Nodes {
			for _, change := range node.Changes {
				if _, deleted := deletedChangeIDs[change.ID]; deleted {
					continue
				}

				stack = append(stack, node.ID)
				break
			}
		}

		for len(stack) > 0 {
			last := len(stack) - 1
			nodeID := stack[last]
			stack = stack[:last]

			if _, valid := validNodeIDs[nodeID]; valid {
				continue
			}
			validNodeIDs[nodeID] = struct{}{}
			stack = append(stack, parentsByNodeID[nodeID]...)
		}

		// 7. Collect invalid nodes and every change they own.
		semanticNodeIDs := make([]string, 0)
		for _, node := range domainGraph.Nodes {
			if _, valid := validNodeIDs[node.ID]; valid {
				continue
			}

			semanticNodeIDs = append(semanticNodeIDs, node.ID)
			for _, change := range node.Changes {
				if _, deleted := deletedChangeIDs[change.ID]; deleted {
					continue
				}

				deletedChangeIDs[change.ID] = struct{}{}
				changesToDelete = append(changesToDelete, change.ID)
			}
		}

		// 8. Collect chunks and root pointers owned by the deleted graph fragments.
		chunkIDs, err := storage.GetRelationDestinationIDs(
			ctx,
			transaction,
			changesToDelete,
			string(models.SemanticRelationKindChunk),
		)
		if err != nil {
			return err
		}

		rootPointerIDs := make([]string, 0, 1)
		for _, relation := range persistedRelations {
			if relation.Kind != string(models.SemanticRelationKindRoot) {
				continue
			}
			if _, valid := validNodeIDs[relation.DestinationID]; !valid {
				rootPointerIDs = append(rootPointerIDs, relation.OriginID)
			}
		}

		// 9. Delete technical nodes, semantic nodes, and root pointers in dependency order.
		if err := storage.DeleteNodes(ctx, transaction, chunkIDs); err != nil {
			return err
		}
		if err := storage.DeleteNodes(ctx, transaction, changesToDelete); err != nil {
			return err
		}
		if err := storage.DeleteNodes(ctx, transaction, semanticNodeIDs); err != nil {
			return err
		}
		if err := storage.DeleteNodes(ctx, transaction, rootPointerIDs); err != nil {
			return err
		}

		return nil
	}); err != nil {
		return fmt.Errorf("delete semantic changes: %w", err)
	}

	return nil
}

func (r Repository) DeleteNode(ctx context.Context, nodeID string) error {
	return r.DeleteNodes(ctx, []string{nodeID})
}

func (r Repository) DeleteNodes(ctx context.Context, nodeIDs []string) error {
	// 0. Treat an empty batch as a no-op.
	if len(nodeIDs) == 0 {
		return nil
	}

	// 1. Resolve the storage and coder dependencies.
	storage, err := r.Container.MakeGraphStorage(ctx)
	if err != nil {
		return fmt.Errorf("make graph storage: %w", err)
	}

	coder := r.Container.MakeSemanticGraphCoder()

	// 2. Delete the requested subtrees and prune invalid nodes in one transaction.
	if err := storage.WithinTransaction(ctx, func(transaction *sql.Tx) error {
		// 3. Load and decode the complete current graph.
		persistedNodes, err := storage.GetNodes(ctx, transaction, nil)
		if err != nil {
			return err
		}
		persistedAttributes, err := storage.GetAttributes(ctx, transaction, nil)
		if err != nil {
			return err
		}
		persistedRelations, err := storage.GetRelations(ctx, transaction, nil)
		if err != nil {
			return err
		}

		domainGraph, err := coder.DecodeGraph(entities.Graph{
			Nodes:      persistedNodes,
			Attributes: persistedAttributes,
			Relations:  persistedRelations,
		})
		if err != nil {
			return fmt.Errorf("decode semantic graph: %w", err)
		}
		if len(domainGraph.Nodes) == 0 {
			return nil
		}

		// 4. Index semantic nodes and their parent relations.
		nodesByID := make(map[string]models.SemanticNode, len(domainGraph.Nodes))
		parentsByNodeID := make(map[string][]string)
		for _, node := range domainGraph.Nodes {
			nodesByID[node.ID] = node
			for _, childID := range node.ChildrenIDs {
				parentsByNodeID[childID] = append(parentsByNodeID[childID], node.ID)
			}
		}

		// 5. Expand the requested identifiers into complete deleted subtrees.
		deletedSubtrees := make(map[string]struct{})
		stack := make([]string, 0, len(nodeIDs))
		for _, nodeID := range nodeIDs {
			if _, exists := nodesByID[nodeID]; exists {
				stack = append(stack, nodeID)
			}
		}
		if len(stack) == 0 {
			return nil
		}

		for len(stack) > 0 {
			last := len(stack) - 1
			nodeID := stack[last]
			stack = stack[:last]

			if _, deleted := deletedSubtrees[nodeID]; deleted {
				continue
			}
			deletedSubtrees[nodeID] = struct{}{}
			stack = append(stack, nodesByID[nodeID].ChildrenIDs...)
		}

		// 6. Mark every remaining node that contains or leads to changes as valid.
		validNodeIDs := make(map[string]struct{})
		stack = stack[:0]
		for _, node := range domainGraph.Nodes {
			if _, deleted := deletedSubtrees[node.ID]; deleted {
				continue
			}
			if len(node.Changes) > 0 {
				stack = append(stack, node.ID)
			}
		}

		for len(stack) > 0 {
			last := len(stack) - 1
			nodeID := stack[last]
			stack = stack[:last]

			if _, deleted := deletedSubtrees[nodeID]; deleted {
				continue
			}
			if _, valid := validNodeIDs[nodeID]; valid {
				continue
			}
			validNodeIDs[nodeID] = struct{}{}
			stack = append(stack, parentsByNodeID[nodeID]...)
		}

		// 7. Collect invalid semantic nodes and their owned changes.
		semanticNodeIDs := make([]string, 0)
		changeIDs := make([]string, 0)
		for _, node := range domainGraph.Nodes {
			if _, valid := validNodeIDs[node.ID]; valid {
				continue
			}

			semanticNodeIDs = append(semanticNodeIDs, node.ID)
			for _, change := range node.Changes {
				changeIDs = append(changeIDs, change.ID)
			}
		}

		// 8. Collect chunks and root pointers owned by the deleted graph fragments.
		chunkIDs, err := storage.GetRelationDestinationIDs(
			ctx,
			transaction,
			changeIDs,
			string(models.SemanticRelationKindChunk),
		)
		if err != nil {
			return err
		}

		rootPointerIDs := make([]string, 0, 1)
		for _, relation := range persistedRelations {
			if relation.Kind != string(models.SemanticRelationKindRoot) {
				continue
			}
			if _, valid := validNodeIDs[relation.DestinationID]; !valid {
				rootPointerIDs = append(rootPointerIDs, relation.OriginID)
			}
		}

		// 9. Delete technical nodes, semantic nodes, and root pointers in dependency order.
		if err := storage.DeleteNodes(ctx, transaction, chunkIDs); err != nil {
			return err
		}
		if err := storage.DeleteNodes(ctx, transaction, changeIDs); err != nil {
			return err
		}
		if err := storage.DeleteNodes(ctx, transaction, semanticNodeIDs); err != nil {
			return err
		}
		if err := storage.DeleteNodes(ctx, transaction, rootPointerIDs); err != nil {
			return err
		}

		return nil
	}); err != nil {
		return fmt.Errorf("delete semantic nodes: %w", err)
	}

	return nil
}
