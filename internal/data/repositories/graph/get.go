package graph

import (
	"context"
	"database/sql"
	"fmt"

	"poc/internal/data/entities"
	"poc/internal/domain/models"
)

func (r Repository) GetGraph(ctx context.Context) (models.SemanticGraph, error) {
	// 0. Resolve the graph storage.
	storage, err := r.Container.MakeGraphStorage(ctx)
	if err != nil {
		return models.SemanticGraph{}, fmt.Errorf("make graph storage: %w", err)
	}

	// 1. Load all persisted nodes.
	nodes, err := storage.GetNodes(ctx, storage, nil)
	if err != nil {
		return models.SemanticGraph{}, err
	}

	// 2. Load all persisted attributes.
	attributes, err := storage.GetAttributes(ctx, storage, nil)
	if err != nil {
		return models.SemanticGraph{}, err
	}

	// 3. Load all persisted relations.
	relations, err := storage.GetRelations(ctx, storage, nil)
	if err != nil {
		return models.SemanticGraph{}, err
	}

	// 4. Decode the persisted graph into the domain model.
	result, err := r.Container.MakeSemanticGraphCoder().DecodeGraph(entities.Graph{
		Nodes:      nodes,
		Attributes: attributes,
		Relations:  relations,
	})
	if err != nil {
		return models.SemanticGraph{}, fmt.Errorf("decode semantic graph: %w", err)
	}

	return result, nil
}

func (r Repository) GetNode(ctx context.Context, nodeID string) (models.SemanticNode, error) {
	// 0. Resolve the graph storage.
	storage, err := r.Container.MakeGraphStorage(ctx)
	if err != nil {
		return models.SemanticNode{}, fmt.Errorf("make graph storage: %w", err)
	}

	// 1. Build the persisted node fragment from one consistent snapshot.
	graph := entities.Graph{}
	if err := storage.WithinTransaction(ctx, func(transaction *sql.Tx) error {
		// 2. Load the requested semantic node.
		nodes, err := storage.GetNodes(ctx, transaction, []string{nodeID})
		if err != nil {
			return err
		}
		if len(nodes) == 0 {
			return fmt.Errorf("semantic node %q not found", nodeID)
		}
		graph.Nodes = append(graph.Nodes, nodes...)

		// 3. Load the node's child and change relations.
		nodeRelations, err := storage.GetRelations(
			ctx,
			transaction,
			[]string{nodeID},
		)
		if err != nil {
			return err
		}
		graph.Relations = append(graph.Relations, nodeRelations...)

		// 4. Collect and load the node's changes and their relations.
		changeIDs := make([]string, 0)
		for _, relation := range nodeRelations {
			if relation.Kind == string(models.SemanticRelationKindChange) {
				changeIDs = append(changeIDs, relation.DestinationID)
			}
		}

		changeNodes, err := storage.GetNodes(ctx, transaction, changeIDs)
		if err != nil {
			return err
		}
		graph.Nodes = append(graph.Nodes, changeNodes...)

		changeRelations, err := storage.GetRelations(ctx, transaction, changeIDs)
		if err != nil {
			return err
		}
		graph.Relations = append(graph.Relations, changeRelations...)

		// 5. Collect and load the chunks owned by the changes.
		chunkIDs := make([]string, 0)
		for _, relation := range changeRelations {
			if relation.Kind == string(models.SemanticRelationKindChunk) {
				chunkIDs = append(chunkIDs, relation.DestinationID)
			}
		}

		chunkNodes, err := storage.GetNodes(ctx, transaction, chunkIDs)
		if err != nil {
			return err
		}
		graph.Nodes = append(graph.Nodes, chunkNodes...)

		// 6. Load attributes for the semantic node, its changes, and its chunks.
		attributeNodeIDsCapacity := 1 + len(changeIDs) + len(chunkIDs)
		attributeNodeIDs := make([]string, 0, attributeNodeIDsCapacity)
		attributeNodeIDs = append(attributeNodeIDs, nodeID)
		attributeNodeIDs = append(attributeNodeIDs, changeIDs...)
		attributeNodeIDs = append(attributeNodeIDs, chunkIDs...)

		attributes, err := storage.GetAttributes(ctx, transaction, attributeNodeIDs)
		if err != nil {
			return err
		}
		graph.Attributes = append(graph.Attributes, attributes...)

		return nil
	}); err != nil {
		return models.SemanticNode{}, fmt.Errorf("get semantic node %q: %w", nodeID, err)
	}

	// 7. Decode the persisted fragment into one domain node.
	result, err := r.Container.MakeSemanticGraphCoder().DecodeNode(nodeID, graph)
	if err != nil {
		return models.SemanticNode{}, fmt.Errorf("decode semantic node %q: %w", nodeID, err)
	}

	return result, nil
}
