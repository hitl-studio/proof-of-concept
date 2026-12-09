package graph

import (
	"fmt"
	"strconv"
	"strings"

	"poc/internal/domain/models"
)

func (Formatter) FormatWorkspace(graph models.SemanticGraph) (string, error) {
	if graph.RootID == "" && len(graph.Nodes) == 0 {
		return "semantic workspace: empty", nil
	}

	var result writer
	result.line(0, "semantic workspace:")
	if err := writeGraph(&result, graph, 1); err != nil {
		return "", fmt.Errorf("format semantic workspace: %w", err)
	}

	return result.String(), nil
}

func (Formatter) FormatSubtrees(subtrees []models.SemanticGraph) (string, error) {
	if len(subtrees) == 0 {
		return "semantic subtrees: empty", nil
	}

	var result writer
	result.line(0, "semantic subtrees:")
	for index, subtree := range subtrees {
		if err := writeGraph(&result, subtree, 1); err != nil {
			return "", fmt.Errorf("format semantic subtree %d: %w", index, err)
		}
	}

	return result.String(), nil
}

func writeGraph(result *writer, graph models.SemanticGraph, indent int) error {
	if graph.RootID == "" {
		return fmt.Errorf("semantic graph root is empty")
	}

	nodes := make(map[string]models.SemanticNode, len(graph.Nodes))
	for _, node := range graph.Nodes {
		if node.ID == "" {
			return fmt.Errorf("semantic graph contains a node with an empty ID")
		}
		if _, exists := nodes[node.ID]; exists {
			return fmt.Errorf("semantic node %q occurs more than once", node.ID)
		}
		nodes[node.ID] = node
	}

	if _, exists := nodes[graph.RootID]; !exists {
		return fmt.Errorf("semantic root node %q not found", graph.RootID)
	}

	visited := make(map[string]struct{}, len(nodes))
	ancestors := make(map[string]struct{})
	if err := writeNode(result, graph.RootID, nodes, visited, ancestors, indent); err != nil {
		return err
	}
	if len(visited) != len(nodes) {
		return fmt.Errorf("semantic graph contains nodes unreachable from root %q", graph.RootID)
	}

	return nil
}

func writeNode(
	result *writer,
	nodeID string,
	nodes map[string]models.SemanticNode,
	visited map[string]struct{},
	ancestors map[string]struct{},
	indent int,
) error {

	node, exists := nodes[nodeID]
	if !exists {
		return fmt.Errorf("semantic node %q not found", nodeID)
	}
	if _, cyclic := ancestors[nodeID]; cyclic {
		return fmt.Errorf("semantic graph contains a cycle at node %q", nodeID)
	}
	if _, alreadyWritten := visited[nodeID]; alreadyWritten {
		result.line(indent, "- node_id: "+nodeID)
		result.line(indent+1, "reference: true")
		return nil
	}

	visited[nodeID] = struct{}{}
	ancestors[nodeID] = struct{}{}
	defer delete(ancestors, nodeID)

	result.line(indent, "- node_id: "+node.ID)
	result.line(indent+1, "type: "+strconv.Quote(node.Type))
	if len(node.States) > 0 {
		states := make([]string, 0, len(node.States))
		for _, state := range node.States {
			states = append(states, string(state))
		}
		result.line(indent+1, "states: ["+strings.Join(states, ", ")+"]")
	}

	if len(node.Changes) > 0 {
		result.line(indent+1, "changes:")
		for _, change := range node.Changes {
			if err := writeCompactChange(result, change, indent+2); err != nil {
				return fmt.Errorf("format semantic node %q: %w", node.ID, err)
			}
		}
	}

	if len(node.ChildrenIDs) > 0 {
		result.line(indent+1, "children:")
		for _, childID := range node.ChildrenIDs {
			if err := writeNode(result, childID, nodes, visited, ancestors, indent+2); err != nil {
				return fmt.Errorf("format child of semantic node %q: %w", node.ID, err)
			}
		}
	}

	return nil
}
