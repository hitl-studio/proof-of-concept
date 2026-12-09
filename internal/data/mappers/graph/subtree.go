package graph

import (
	"fmt"

	"github.com/google/uuid"

	data "poc/internal/data/models"
	domain "poc/internal/domain/models"
)

func (m Mapper) MapSubtree(input data.SemanticSubtree) (domain.SemanticGraph, error) {
	// 0. Reject an empty semantic subtree.
	if len(input.Nodes) == 0 {
		return domain.SemanticGraph{}, fmt.Errorf("semantic subtree is empty")
	}

	// 1. Index the transport nodes and locate the single subtree root.
	inputsByReference := make(map[string]data.SemanticSubtreeNode, len(input.Nodes))
	childrenByReference := make(map[string][]string, len(input.Nodes))
	rootReference := ""

	for index, node := range input.Nodes {
		if node.Reference == "" {
			return domain.SemanticGraph{}, fmt.Errorf(
				"semantic node %d has empty reference",
				index,
			)
		}
		if node.Type == "" {
			return domain.SemanticGraph{}, fmt.Errorf(
				"semantic node %q type is empty",
				node.Reference,
			)
		}
		if _, exists := inputsByReference[node.Reference]; exists {
			return domain.SemanticGraph{}, fmt.Errorf(
				"semantic node reference %q occurs more than once",
				node.Reference,
			)
		}

		inputsByReference[node.Reference] = node
		if node.ParentReference == "" {
			if rootReference != "" {
				return domain.SemanticGraph{}, fmt.Errorf(
					"semantic subtree has multiple roots %q and %q",
					rootReference,
					node.Reference,
				)
			}
			rootReference = node.Reference
		}
	}

	if rootReference == "" {
		return domain.SemanticGraph{}, fmt.Errorf("semantic subtree has no root")
	}

	// 2. Resolve parent references into ordered child reference lists.
	for _, node := range input.Nodes {
		if node.ParentReference == "" {
			continue
		}
		if _, exists := inputsByReference[node.ParentReference]; !exists {
			return domain.SemanticGraph{}, fmt.Errorf(
				"semantic node %q references missing parent %q",
				node.Reference,
				node.ParentReference,
			)
		}
		childrenByReference[node.ParentReference] = append(
			childrenByReference[node.ParentReference],
			node.Reference,
		)
	}

	// 3. Verify that every transport node is reachable from the root.
	visited := make(map[string]struct{}, len(input.Nodes))
	stack := []string{rootReference}
	for len(stack) > 0 {
		last := len(stack) - 1
		reference := stack[last]
		stack = stack[:last]

		if _, exists := visited[reference]; exists {
			return domain.SemanticGraph{}, fmt.Errorf(
				"semantic subtree contains a cycle at %q",
				reference,
			)
		}
		visited[reference] = struct{}{}
		stack = append(stack, childrenByReference[reference]...)
	}
	if len(visited) != len(input.Nodes) {
		return domain.SemanticGraph{}, fmt.Errorf(
			"semantic subtree contains nodes unreachable from root %q",
			rootReference,
		)
	}

	// 4. Assign a domain identifier to every request-local node reference.
	idsByReference := make(map[string]string, len(input.Nodes))
	for _, node := range input.Nodes {
		idsByReference[node.Reference] = uuid.NewString()
	}

	// 5. Map the transport nodes and their changes to domain nodes.
	nodes := make([]domain.SemanticNode, 0, len(input.Nodes))
	for _, inputNode := range input.Nodes {
		changes, err := m.mapChanges(inputNode.Changes)
		if err != nil {
			return domain.SemanticGraph{}, fmt.Errorf(
				"map semantic node %q changes: %w",
				inputNode.Reference,
				err,
			)
		}

		children := childrenByReference[inputNode.Reference]
		childIDs := make([]string, 0, len(children))
		for _, childReference := range children {
			childIDs = append(childIDs, idsByReference[childReference])
		}

		nodes = append(nodes, domain.SemanticNode{
			ID:          idsByReference[inputNode.Reference],
			Type:        inputNode.Type,
			Changes:     changes,
			ChildrenIDs: childIDs,
		})
	}

	// 6. Assemble the domain graph using the identifier assigned to the root.
	return domain.SemanticGraph{
		RootID: idsByReference[rootReference],
		Nodes:  nodes,
	}, nil
}

func (m Mapper) MapSubtrees(inputs []data.SemanticSubtree) ([]domain.SemanticGraph, error) {
	graphs := make([]domain.SemanticGraph, 0, len(inputs))
	for index, input := range inputs {
		graph, err := m.MapSubtree(input)
		if err != nil {
			return nil, fmt.Errorf("map semantic subtree %d: %w", index, err)
		}
		graphs = append(graphs, graph)
	}

	return graphs, nil
}
