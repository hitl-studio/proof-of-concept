package semantic

import (
	"fmt"

	"github.com/google/uuid"

	"poc/internal/data/entities"
	"poc/internal/domain/models"
)

type Coder struct{}

func (c Coder) EncodeGraph(graph models.SemanticGraph) (entities.Graph, error) {
	if graph.RootID == "" && len(graph.Nodes) == 0 {
		return entities.Graph{}, nil
	}
	if graph.RootID == "" {
		return entities.Graph{}, fmt.Errorf("semantic graph has no root")
	}

	rootPointerID := uuid.NewString()
	result := entities.Graph{
		Nodes: []entities.Node{
			{
				ID:   rootPointerID,
				Kind: string(models.SemanticNodeKindRoot),
			},
		},
		Relations: []entities.Relation{
			newRelation(rootPointerID, graph.RootID, models.SemanticRelationKindRoot, 0),
		},
	}

	rootFound := false
	for _, node := range graph.Nodes {
		if node.ID == graph.RootID {
			rootFound = true
		}

		nodeGraph, err := c.EncodeNode(node)
		if err != nil {
			return entities.Graph{}, err
		}
		appendGraph(&result, nodeGraph)
	}

	if !rootFound {
		return entities.Graph{}, fmt.Errorf(
			"semantic graph root node %q not found",
			graph.RootID,
		)
	}

	return result, nil
}

func (c Coder) DecodeGraph(graph entities.Graph) (models.SemanticGraph, error) {
	if len(graph.Nodes) == 0 && len(graph.Attributes) == 0 && len(graph.Relations) == 0 {
		return models.SemanticGraph{}, nil
	}

	index := newGraphIndex(graph)
	rootPointerID := ""
	for _, node := range graph.Nodes {
		if node.Kind != string(models.SemanticNodeKindRoot) {
			continue
		}
		if rootPointerID != "" {
			return models.SemanticGraph{}, fmt.Errorf("semantic graph has multiple root pointers")
		}
		rootPointerID = node.ID
	}
	if rootPointerID == "" {
		return models.SemanticGraph{}, fmt.Errorf("semantic graph root pointer not found")
	}

	rootRelations := sortedRelations(
		index.relations[rootPointerID],
		models.SemanticRelationKindRoot,
	)
	if len(rootRelations) != 1 {
		return models.SemanticGraph{}, fmt.Errorf(
			"semantic graph root pointer has %d root relations instead of 1",
			len(rootRelations),
		)
	}

	result := models.SemanticGraph{
		RootID: rootRelations[0].DestinationID,
	}
	queue := []string{result.RootID}
	visited := make(map[string]struct{})

	for len(queue) > 0 {
		nodeID := queue[0]
		queue = queue[1:]

		if _, ok := visited[nodeID]; ok {
			continue
		}
		visited[nodeID] = struct{}{}

		node, err := c.DecodeNode(nodeID, graph)
		if err != nil {
			return models.SemanticGraph{}, err
		}
		result.Nodes = append(result.Nodes, node)
		queue = append(queue, node.ChildrenIDs...)
	}

	return result, nil
}

func (Coder) EncodeNode(node models.SemanticNode) (entities.Graph, error) {
	graph := entities.Graph{
		Nodes: []entities.Node{
			{
				ID:   node.ID,
				Kind: node.Type,
			},
		},
	}

	for position, state := range node.States {
		graph.Attributes = append(
			graph.Attributes,
			newAttribute(node.ID, models.SemanticAttributeKeyState, string(state), position),
		)
	}

	for position, childID := range node.ChildrenIDs {
		graph.Relations = append(
			graph.Relations,
			newRelation(node.ID, childID, models.SemanticRelationKindChild, position),
		)
	}

	for position, change := range node.Changes {
		changeGraph, err := encodeChange(node.ID, change, position)
		if err != nil {
			return entities.Graph{}, err
		}
		appendGraph(&graph, changeGraph)
	}

	return graph, nil
}

func (Coder) DecodeNode(nodeID string, graph entities.Graph) (models.SemanticNode, error) {
	index := newGraphIndex(graph)
	persistedNode, ok := index.nodes[nodeID]
	if !ok {
		return models.SemanticNode{}, fmt.Errorf("semantic node %q not found", nodeID)
	}

	node := models.SemanticNode{
		ID:   persistedNode.ID,
		Type: persistedNode.Kind,
	}

	for _, attribute := range sortedAttributes(
		index.attributes[nodeID],
		models.SemanticAttributeKeyState,
	) {
		node.States = append(node.States, models.SemanticNodeStateType(attribute.Value))
	}

	for _, relation := range sortedRelations(
		index.relations[nodeID],
		models.SemanticRelationKindChild,
	) {
		node.ChildrenIDs = append(node.ChildrenIDs, relation.DestinationID)
	}

	for _, relation := range sortedRelations(
		index.relations[nodeID],
		models.SemanticRelationKindChange,
	) {
		change, err := decodeChange(relation.DestinationID, index)
		if err != nil {
			return models.SemanticNode{}, err
		}
		node.Changes = append(node.Changes, change)
	}

	return node, nil
}
