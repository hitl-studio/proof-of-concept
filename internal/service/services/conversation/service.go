package conversation

import (
	"sync"

	"poc/internal/core/acp"
	"poc/internal/domain/repositories"
)

type Container interface {
	MakeAcpClient() (*acp.Client, error)
	MakeConversationRepository() repositories.Conversation
}

type Service struct {
	Container Container

	mutex sync.Mutex
	turn  *turn
}
