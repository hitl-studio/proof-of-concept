package repositories

import (
	"context"
	"database/sql"
	"fmt"

	"poc/internal/data/coders/semantic"
	"poc/internal/data/entities"
	"poc/internal/data/storages/graph"
	"poc/internal/domain/models"
)

type SemanticGraphContainer interface {
	MakeGraphStorage(ctx context.Context) (*graph.DB, error)
	MakeSemanticGraphCoder() semantic.Coder
}

type SemanticGraph struct {
	Container SemanticGraphContainer
}

func (g SemanticGraph) GetGraph(ctx context.Context) (models.SemanticGraph, error) {
	// 0. Resolve the graph storage.
	storage, err := g.Container.MakeGraphStorage(ctx)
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
	result, err := g.Container.MakeSemanticGraphCoder().DecodeGraph(entities.Graph{
		Nodes:      nodes,
		Attributes: attributes,
		Relations:  relations,
	})
	if err != nil {
		return models.SemanticGraph{}, fmt.Errorf("decode semantic graph: %w", err)
	}

	return result, nil
}

func (g SemanticGraph) SaveGraph(ctx context.Context, graph models.SemanticGraph) error {
	// 0. Encode the complete domain graph.
	encodedGraph, err := g.Container.MakeSemanticGraphCoder().EncodeGraph(graph)
	if err != nil {
		return fmt.Errorf("encode semantic graph: %w", err)
	}

	// 1. Resolve the graph storage.
	storage, err := g.Container.MakeGraphStorage(ctx)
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

func (g SemanticGraph) DeleteGraph(ctx context.Context) error {
	// 0. Resolve the graph storage.
	storage, err := g.Container.MakeGraphStorage(ctx)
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

func (g SemanticGraph) GetNode(ctx context.Context, nodeID string) (models.SemanticNode, error) {
	// 0. Resolve the graph storage.
	storage, err := g.Container.MakeGraphStorage(ctx)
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
	result, err := g.Container.MakeSemanticGraphCoder().DecodeNode(nodeID, graph)
	if err != nil {
		return models.SemanticNode{}, fmt.Errorf("decode semantic node %q: %w", nodeID, err)
	}

	return result, nil
}

func (g SemanticGraph) UpdateNode(ctx context.Context, node models.SemanticNode) error {
	// 0. Encode the replacement representation of the semantic node.
	encodedNode, err := g.Container.MakeSemanticGraphCoder().EncodeNode(node)
	if err != nil {
		return fmt.Errorf("encode semantic node %q: %w", node.ID, err)
	}
	if len(encodedNode.Nodes) == 0 || encodedNode.Nodes[0].ID != node.ID {
		return fmt.Errorf("encoded semantic node %q has invalid root", node.ID)
	}

	// 1. Resolve the graph storage.
	storage, err := g.Container.MakeGraphStorage(ctx)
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

func (g SemanticGraph) SaveNodes(ctx context.Context, nodes []models.SemanticNode) error {
	// 0. Treat an empty batch as a no-op.
	if len(nodes) == 0 {
		return nil
	}

	// 1. Encode every node and reject duplicate identifiers.
	coder := g.Container.MakeSemanticGraphCoder()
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
	storage, err := g.Container.MakeGraphStorage(ctx)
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

func (g SemanticGraph) DeleteNode(ctx context.Context, nodeID string) error {
	return g.DeleteNodes(ctx, []string{nodeID})
}

func (g SemanticGraph) DeleteNodes(ctx context.Context, nodeIDs []string) error {
	// 0. Treat an empty batch as a no-op.
	if len(nodeIDs) == 0 {
		return nil
	}

	// 1. Resolve the storage and coder dependencies.
	storage, err := g.Container.MakeGraphStorage(ctx)
	if err != nil {
		return fmt.Errorf("make graph storage: %w", err)
	}

	coder := g.Container.MakeSemanticGraphCoder()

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
