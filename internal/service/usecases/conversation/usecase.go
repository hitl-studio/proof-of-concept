package conversation

import "poc/internal/domain/repositories"

type Container interface {
	MakeConversationRepository() repositories.Conversation
}

type UseCase struct {
	Container Container
}
