package project

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"poc/internal/data/models"
)

func (c Controller) Read(
	ctx context.Context,
	request *mcp.CallToolRequest,
	input models.ReadFileInput,
) (*mcp.CallToolResult, any, error) {

	service, err := c.Container.MakeProjectService()
	if err != nil {
		return nil, nil, fmt.Errorf("make project service: %w", err)
	}

	file, err := service.ReadFile(ctx, input.Path)
	if err != nil {
		return nil, nil, fmt.Errorf("read project file: %w", err)
	}

	content := c.Container.
		MakeProjectFormatter().
		FormatTextFile(file)

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: content},
		},
	}, nil, nil
}
