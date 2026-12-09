package registry

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (c Controller) Get(
	ctx context.Context,
	request *mcp.CallToolRequest,
	input struct{},
) (*mcp.CallToolResult, any, error) {

	registry, err := c.Container.
		MakeSemanticRegistryRepository().
		GetRegistry(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("load semantic registry: %w", err)
	}

	content := c.Container.
		MakeSemanticRegistryFormatter().
		Format(registry)

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: content},
		},
	}, nil, nil
}
