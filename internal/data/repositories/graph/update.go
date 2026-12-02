package graph

import (
	"context"
	"database/sql"
	"fmt"

	"poc/internal/domain/models"
)

func (r Repository) UpdateNode(ctx context.Context, node models.SemanticNode) error {
	// 0. Encode the replacement representation of the semantic node.
	encodedNode, err := r.Container.MakeSemanticGraphCoder().EncodeNode(node)
	if err != nil {
		return fmt.Errorf("encode semantic node %q: %w", node.ID, err)
	}
	if len(encodedNode.Nodes) == 0 || encodedNode.Nodes[0].ID != node.ID {
		return fmt.Errorf("encoded semantic node %q has invalid root", node.ID)
	}

	// 1. Resolve the graph storage.
	storage, err := r.Container.MakeGraphStorage(ctx)
	if err != nil {
		return fmt.Errorf("make graph storage: %w", err)
	}

	// 2. Replace the node representation in one transaction.
	if err := storage.WithinTransaction(ctx, func(transaction *sql.Tx) error {
		// 3. Require the semantic node to already exist.
		exists, err := storage.NodeExists(ctx, transaction, node.ID)
		if err != nil {
			return err
		}
		if !exists {
			return fmt.Errorf("semantic node %q not found", node.ID)
		}

		// 4. Collect the old changes and their chunks.
		changeIDs, err := storage.GetRelationDestinationIDs(
			ctx,
			transaction,
			[]string{node.ID},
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

		// 5. Delete the old technical nodes owned by the semantic node.
		if err := storage.DeleteNodes(ctx, transaction, chunkIDs); err != nil {
			return err
		}
		if err := storage.DeleteNodes(ctx, transaction, changeIDs); err != nil {
			return err
		}

		// 6. Delete the old attributes and outgoing relations.
		if err := storage.DeleteAttributes(ctx, transaction, []string{node.ID}); err != nil {
			return err
		}
		if err := storage.DeleteRelations(ctx, transaction, []string{node.ID}); err != nil {
			return err
		}

		// 7. Update the persisted kind of the semantic node.
		if err := storage.SetNodeKind(
			ctx,
			transaction,
			node.ID,
			encodedNode.Nodes[0].Kind,
		); err != nil {
			return err
		}

		// 8. Insert the replacement changes and chunks.
		if err := storage.InsertNodes(ctx, transaction, encodedNode.Nodes[1:]); err != nil {
			return err
		}

		// 9. Insert the replacement attributes.
		if err := storage.InsertAttributes(ctx, transaction, encodedNode.Attributes); err != nil {
			return err
		}

		// 10. Insert the replacement child, change, and chunk relations.
		if err := storage.InsertRelations(ctx, transaction, encodedNode.Relations); err != nil {
			return err
		}

		return nil
	}); err != nil {
		return fmt.Errorf("update semantic node %q: %w", node.ID, err)
	}

	return nil
}
