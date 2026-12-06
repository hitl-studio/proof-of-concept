package conversation

import (
	"poc/internal/domain/repositories"
	"poc/internal/service/services"
)

type Container interface {
	MakeConversationService() *services.Conversation
	MakeConversationRepository() repositories.Conversation
}

type UseCase struct {
	Container Container
}
