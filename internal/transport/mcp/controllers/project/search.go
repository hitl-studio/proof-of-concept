package project

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"poc/internal/data/models"
)

func (c Controller) Search(
	ctx context.Context,
	request *mcp.CallToolRequest,
	input models.SearchFilesInput,
) (*mcp.CallToolResult, any, error) {

	service, err := c.Container.MakeProjectService()
	if err != nil {
		return nil, nil, fmt.Errorf("make project service: %w", err)
	}

	result, err := service.Search(
		ctx,
		input.Query,
		input.Path,
		input.MaxResults,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("search project files: %w", err)
	}

	content := c.Container.
		MakeProjectFormatter().
		FormatSearchResult(result)

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: content},
		},
	}, nil, nil
}
