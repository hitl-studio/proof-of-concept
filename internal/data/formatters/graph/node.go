package graph

import (
	"fmt"
	"strconv"

	"poc/internal/domain/models"
)

func (Formatter) FormatNodeContents(nodes []models.SemanticNode) (string, error) {
	if len(nodes) == 0 {
		return "semantic nodes: empty", nil
	}

	var result writer
	result.line(0, "semantic nodes:")
	for _, node := range nodes {
		if node.ID == "" {
			return "", fmt.Errorf("format semantic node: node ID is empty")
		}

		result.line(1, "- node_id: "+node.ID)
		result.line(2, "type: "+strconv.Quote(node.Type))
		if len(node.Changes) == 0 {
			continue
		}

		result.line(2, "changes:")
		for _, change := range node.Changes {
			if err := writeCompactChange(&result, change, 3); err != nil {
				return "", fmt.Errorf("format semantic node %q: %w", node.ID, err)
			}
		}
	}

	return result.String(), nil
}
