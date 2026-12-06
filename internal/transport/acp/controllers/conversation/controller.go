package conversation

import "poc/internal/service/services"

type Container interface {
	MakeConversationService() *services.Conversation
}

type Controller struct {
	Container Container
}
