package container

import (
	"poc/internal/core/mcp"
	"poc/internal/transport/acp/client"
	"poc/internal/transport/acp/controllers/conversation"
	"poc/internal/transport/mcp/controllers/graph"
	"poc/internal/transport/mcp/controllers/project"
	"poc/internal/transport/mcp/controllers/registry"
	"poc/internal/transport/mcp/server"

	"github.com/caelis-labs/acp-go-sdk"
)

// Transient

func (c *Composition) MakeMcpRouter() mcp.Router {
	return server.Router{
		Container: c,
	}
}

func (c *Composition) MakeMcpRegistryController() registry.Controller {
	return registry.Controller{
		Container: c,
	}
}

func (c *Composition) MakeMcpProjectController() project.Controller {
	return project.Controller{
		Container: c,
	}
}

func (c *Composition) MakeMcpGraphController() graph.Controller {
	return graph.Controller{
		Container: c,
	}
}

func (c *Composition) MakeAcpRouter() acp.Client {
	return client.Router{
		Container: c,
	}

}

func (c *Composition) MakeAcpConversationController() conversation.Controller {
	return conversation.Controller{
		Container: c,
	}
}
