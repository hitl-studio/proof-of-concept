package semantic

import (
	"poc/internal/data/entities"
)

type graphIndex struct {
	nodes      map[string]entities.Node
	attributes map[string][]entities.Attribute
	relations  map[string][]entities.Relation
}

func newGraphIndex(graph entities.Graph) graphIndex {
	index := graphIndex{
		nodes:      make(map[string]entities.Node, len(graph.Nodes)),
		attributes: make(map[string][]entities.Attribute),
		relations:  make(map[string][]entities.Relation),
	}

	for _, node := range graph.Nodes {
		index.nodes[node.ID] = node
	}
	for _, attribute := range graph.Attributes {
		index.attributes[attribute.NodeID] = append(index.attributes[attribute.NodeID], attribute)
	}
	for _, relation := range graph.Relations {
		index.relations[relation.OriginID] = append(index.relations[relation.OriginID], relation)
	}

	return index
}

func appendGraph(destination *entities.Graph, source entities.Graph) {
	destination.Nodes = append(destination.Nodes, source.Nodes...)
	destination.Attributes = append(destination.Attributes, source.Attributes...)
	destination.Relations = append(destination.Relations, source.Relations...)
}
