package container

import (
	"poc/internal/transport/acp/client"
	"poc/internal/transport/acp/controllers"

	acp "github.com/caelis-labs/acp-go-sdk"
)

// Transient

func (c *Composition) MakeAcpRouter() acp.Client {
	return client.Router{
		Container: c,
	}

}

func (c *Composition) MakeAcpConversationController() controllers.Conversation {
	return controllers.Conversation{
		Container: c,
	}
}
