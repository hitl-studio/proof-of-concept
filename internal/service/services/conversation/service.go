package conversation

import (
	"sync"

	"poc/internal/domain/repositories"
	acpservice "poc/internal/service/services/acp"
)

type Container interface {
	MakeACPService() *acpservice.Service
	MakeConversationRepository() repositories.Conversation
}

type Service struct {
	Container Container

	mutex sync.Mutex
	turn  *turn
}
