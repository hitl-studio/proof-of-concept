package graph

import (
	"context"
	"fmt"
	"poc/internal/data/models"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (c Controller) CreateWorkspace(
	ctx context.Context,
	request *mcp.CallToolRequest,
	input models.CreateSemanticWorkspaceInput,
) (*mcp.CallToolResult, any, error) {

	workspace, err := c.Container.
		MakeSemanticGraphMapper().
		MapSubtree(input.Root)
	if err != nil {
		return nil, nil, fmt.Errorf("map semantic workspace: %w", err)
	}

	if err := c.Container.
		MakeSemanticGraphService().
		CreateWorkspace(ctx, workspace); err != nil {
		return nil, nil, fmt.Errorf("create semantic workspace: %w", err)
	}

	content, err := c.Container.
		MakeSemanticGraphFormatter().
		FormatWorkspace(workspace)
	if err != nil {
		return nil, nil, fmt.Errorf("format created semantic workspace: %w", err)
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: content},
		},
	}, nil, nil
}

func (c Controller) GetWorkspace(
	ctx context.Context,
	request *mcp.CallToolRequest,
	input struct{},
) (*mcp.CallToolResult, any, error) {

	workspace, err := c.Container.MakeSemanticGraphService().GetWorkspace(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("get semantic workspace: %w", err)
	}

	content, err := c.Container.
		MakeSemanticGraphFormatter().
		FormatWorkspace(workspace)
	if err != nil {
		return nil, nil, fmt.Errorf("format semantic workspace: %w", err)
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: content},
		},
	}, nil, nil
}
