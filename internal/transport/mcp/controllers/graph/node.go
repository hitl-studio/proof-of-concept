package graph

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"poc/internal/data/models"
)

func (c Controller) ReplaceNodeContents(
	ctx context.Context,
	request *mcp.CallToolRequest,
	input models.ReplaceSemanticNodeContentsInput,
) (*mcp.CallToolResult, any, error) {

	nodes, err := c.Container.
		MakeSemanticGraphMapper().
		MapNodeContents(input.Nodes)
	if err != nil {
		return nil, nil, fmt.Errorf("map semantic node contents: %w", err)
	}

	if err := c.Container.
		MakeSemanticGraphService().
		ReplaceNodeContents(ctx, nodes); err != nil {
		return nil, nil, fmt.Errorf("replace semantic node contents: %w", err)
	}

	content, err := c.Container.
		MakeSemanticGraphFormatter().
		FormatNodeContents(nodes)
	if err != nil {
		return nil, nil, fmt.Errorf("format replaced semantic node contents: %w", err)
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: content},
		},
	}, nil, nil
}
