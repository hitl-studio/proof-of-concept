package graph

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"poc/internal/data/models"
)

func (c Controller) GetChanges(
	ctx context.Context,
	request *mcp.CallToolRequest,
	input models.GetSemanticChangesInput,
) (*mcp.CallToolResult, any, error) {

	changes, err := c.Container.
		MakeSemanticGraphService().
		GetChanges(ctx, input.ChangeIDs)
	if err != nil {
		return nil, nil, fmt.Errorf("get semantic changes: %w", err)
	}

	content, err := c.Container.
		MakeSemanticGraphFormatter().
		FormatChanges(changes)
	if err != nil {
		return nil, nil, fmt.Errorf("format semantic changes: %w", err)
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: content},
		},
	}, nil, nil
}
