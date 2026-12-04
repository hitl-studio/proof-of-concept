package graph

import (
	"context"
	"database/sql"
	"fmt"
	"slices"

	"poc/internal/data/entities"
	"poc/internal/domain/models"
)

func (r Repository) SaveGraph(ctx context.Context, graph models.SemanticGraph) error {
	// 0. Encode the complete domain graph.
	encodedGraph, err := r.Container.MakeSemanticGraphCoder().EncodeGraph(graph)
	if err != nil {
		return fmt.Errorf("encode semantic graph: %w", err)
	}

	// 1. Resolve the graph storage.
	storage, err := r.Container.MakeGraphStorage(ctx)
	if err != nil {
		return fmt.Errorf("make graph storage: %w", err)
	}

	// 2. Replace the complete persisted graph in one transaction.
	if err := storage.WithinTransaction(ctx, func(transaction *sql.Tx) error {
		// 3. Remove the previous relations, attributes, and nodes.
		if err := storage.DeleteAllRelations(ctx, transaction); err != nil {
			return err
		}
		if err := storage.DeleteAllAttributes(ctx, transaction); err != nil {
			return err
		}
		if err := storage.DeleteAllNodes(ctx, transaction); err != nil {
			return err
		}

		// 4. Insert the new nodes before their dependent data.
		if err := storage.InsertNodes(ctx, transaction, encodedGraph.Nodes); err != nil {
			return err
		}

		// 5. Insert the new attributes.
		if err := storage.InsertAttributes(ctx, transaction, encodedGraph.Attributes); err != nil {
			return err
		}

		// 6. Insert the new relations after all referenced nodes exist.
		if err := storage.InsertRelations(ctx, transaction, encodedGraph.Relations); err != nil {
			return err
		}

		return nil
	}); err != nil {
		return fmt.Errorf("save semantic graph: %w", err)
	}

	return nil
}

func (r Repository) SaveNodeState(
	ctx context.Context,
	nodeID string,
	state models.SemanticNodeStateType,
) error {

	// 0. Load the complete semantic node representation.
	node, err := r.GetNode(ctx, nodeID)
	if err != nil {
		return fmt.Errorf("get semantic node %q: %w", nodeID, err)
	}

	// 1. Treat an already persisted state as a successful no-op.
	if slices.Contains(node.States, state) {
		return nil
	}

	// 2. Append the new state without changing the existing state order.
	node.States = append(node.States, state)

	// 3. Persist the updated semantic node representation.
	if err := r.UpdateNode(ctx, node); err != nil {
		return fmt.Errorf("save semantic node %q state %q: %w", nodeID, state, err)
	}

	return nil
}

func (r Repository) SaveNodes(ctx context.Context, nodes []models.SemanticNode) error {
	// 0. Treat an empty batch as a no-op.
	if len(nodes) == 0 {
		return nil
	}

	// 1. Encode every node and reject duplicate identifiers.
	coder := r.Container.MakeSemanticGraphCoder()
	encodedNodes := make([]entities.Graph, 0, len(nodes))
	seenNodeIDs := make(map[string]struct{}, len(nodes))

	for _, node := range nodes {
		if _, exists := seenNodeIDs[node.ID]; exists {
			return fmt.Errorf("semantic node %q occurs more than once", node.ID)
		}
		seenNodeIDs[node.ID] = struct{}{}

		encodedNode, err := coder.EncodeNode(node)
		if err != nil {
			return fmt.Errorf("encode semantic node %q: %w", node.ID, err)
		}
		if len(encodedNode.Nodes) == 0 || encodedNode.Nodes[0].ID != node.ID {
			return fmt.Errorf("encoded semantic node %q has invalid root", node.ID)
		}

		encodedNodes = append(encodedNodes, encodedNode)
	}

	// 2. Resolve the graph storage.
	storage, err := r.Container.MakeGraphStorage(ctx)
	if err != nil {
		return fmt.Errorf("make graph storage: %w", err)
	}

	// 3. Save the complete batch in one transaction.
	if err := storage.WithinTransaction(ctx, func(transaction *sql.Tx) error {
		// 4. Split the batch into existing and new semantic nodes.
		existingNodeIDs := make([]string, 0, len(nodes))
		existingNodeIDSet := make(map[string]struct{}, len(nodes))
		newNodes := make([]entities.Node, 0, len(nodes))

		for index, node := range nodes {
			exists, err := storage.NodeExists(ctx, transaction, node.ID)
			if err != nil {
				return err
			}

			if exists {
				existingNodeIDs = append(existingNodeIDs, node.ID)
				existingNodeIDSet[node.ID] = struct{}{}
				continue
			}

			newNodes = append(newNodes, encodedNodes[index].Nodes[0])
		}

		// 5. Collect the old changes and chunks of existing nodes.
		changeIDs, err := storage.GetRelationDestinationIDs(
			ctx,
			transaction,
			existingNodeIDs,
			string(models.SemanticRelationKindChange),
		)
		if err != nil {
			return err
		}

		chunkIDs, err := storage.GetRelationDestinationIDs(
			ctx,
			transaction,
			changeIDs,
			string(models.SemanticRelationKindChunk),
		)
		if err != nil {
			return err
		}

		// 6. Delete the old technical nodes and owned data of existing nodes.
		if err := storage.DeleteNodes(ctx, transaction, chunkIDs); err != nil {
			return err
		}
		if err := storage.DeleteNodes(ctx, transaction, changeIDs); err != nil {
			return err
		}
		if err := storage.DeleteAttributes(ctx, transaction, existingNodeIDs); err != nil {
			return err
		}
		if err := storage.DeleteRelations(ctx, transaction, existingNodeIDs); err != nil {
			return err
		}

		// 7. Update the persisted kinds of existing semantic nodes.
		for index, node := range nodes {
			if _, exists := existingNodeIDSet[node.ID]; !exists {
				continue
			}

			persistedNode := encodedNodes[index].Nodes[0]
			if err := storage.SetNodeKind(
				ctx,
				transaction,
				persistedNode.ID,
				persistedNode.Kind,
			); err != nil {
				return err
			}
		}

		// 8. Insert the new semantic nodes before creating relations to them.
		if err := storage.InsertNodes(ctx, transaction, newNodes); err != nil {
			return err
		}

		// 9. Merge the encoded technical nodes, attributes, and relations.
		technicalNodes := make([]entities.Node, 0)
		attributes := make([]entities.Attribute, 0)
		relations := make([]entities.Relation, 0)
		for _, encodedNode := range encodedNodes {
			technicalNodes = append(technicalNodes, encodedNode.Nodes[1:]...)
			attributes = append(attributes, encodedNode.Attributes...)
			relations = append(relations, encodedNode.Relations...)
		}

		// 10. Insert the merged technical nodes, attributes, and relations.
		if err := storage.InsertNodes(ctx, transaction, technicalNodes); err != nil {
			return err
		}
		if err := storage.InsertAttributes(ctx, transaction, attributes); err != nil {
			return err
		}
		if err := storage.InsertRelations(ctx, transaction, relations); err != nil {
			return err
		}

		return nil
	}); err != nil {
		return fmt.Errorf("save semantic nodes: %w", err)
	}

	return nil
}
