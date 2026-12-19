package acp

import (
	"poc/internal/core"

	acp "github.com/caelis-labs/acp-go-sdk"
	io "github.com/caelis-labs/acp-go-sdk/transport/stdio"
)

type Container interface {
	MakeLogger() (*core.Logger, error)
	MakeAcpRouter() acp.Client
}

type Config struct {
	Command    io.Command
	ClientInfo *acp.Implementation
	MCPServers []acp.McpServer
}

type Client struct {
	process       *io.ClientProcess
	sessionID     acp.SessionId
	configOptions []acp.SessionConfigOption
}
