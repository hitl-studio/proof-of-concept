package project

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"poc/internal/data/models"
)

func (c Controller) List(
	ctx context.Context,
	request *mcp.CallToolRequest,
	input models.ListFilesInput,
) (*mcp.CallToolResult, any, error) {

	service, err := c.Container.MakeProjectService()
	if err != nil {
		return nil, nil, fmt.Errorf("make project service: %w", err)
	}

	directory, err := service.ListDirectory(ctx, input.Path)
	if err != nil {
		return nil, nil, fmt.Errorf("list project directory: %w", err)
	}

	content := c.Container.
		MakeProjectFormatter().
		FormatDirectory(directory)

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: content},
		},
	}, nil, nil
}
