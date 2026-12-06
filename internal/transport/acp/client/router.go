package client

import "poc/internal/transport/acp/controllers"

type Container interface {
	MakeAcpConversationController() controllers.Conversation
}

type Router struct {
	Container Container
}
