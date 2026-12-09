package graph

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"poc/internal/data/models"
)

func (c Controller) AppendSubtrees(
	ctx context.Context,
	request *mcp.CallToolRequest,
	input models.AppendSemanticSubtreesInput,
) (*mcp.CallToolResult, any, error) {

	subtrees, err := c.Container.
		MakeSemanticGraphMapper().
		MapSubtrees(input.Subtrees)
	if err != nil {
		return nil, nil, fmt.Errorf("map semantic subtrees: %w", err)
	}

	if err := c.Container.
		MakeSemanticGraphService().
		AppendSubtrees(ctx, input.ParentID, subtrees); err != nil {
		return nil, nil, fmt.Errorf("append semantic subtrees: %w", err)
	}

	content, err := c.Container.
		MakeSemanticGraphFormatter().
		FormatSubtrees(subtrees)
	if err != nil {
		return nil, nil, fmt.Errorf("format appended semantic subtrees: %w", err)
	}
	content = "parent_id: " + input.ParentID + "\n" + content

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: content},
		},
	}, nil, nil
}

func (c Controller) DeleteSubtrees(
	ctx context.Context,
	request *mcp.CallToolRequest,
	input models.DeleteSemanticSubtreesInput,
) (*mcp.CallToolResult, any, error) {

	if err := c.Container.
		MakeSemanticGraphService().
		DeleteSubtrees(ctx, input.NodeIDs); err != nil {
		return nil, nil, fmt.Errorf("delete semantic subtrees: %w", err)
	}

	var content strings.Builder
	content.WriteString("semantic subtree deletion completed")
	if len(input.NodeIDs) == 0 {
		content.WriteString("\nrequested_root_ids: []")
	} else {
		content.WriteString("\nrequested_root_ids:")
		for _, nodeID := range input.NodeIDs {
			content.WriteString("\n  - ")
			content.WriteString(strconv.Quote(nodeID))
		}
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: content.String()},
		},
	}, nil, nil
}
