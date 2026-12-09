package mcp

import "github.com/modelcontextprotocol/go-sdk/mcp"

type Router interface {
	RegisterTools(server *mcp.Server)
}
