package conversation

import (
	"context"

	"poc/internal/data/mappers"
	"poc/internal/data/storages"
)

type Container interface {
	MakeConversationStorage(ctx context.Context) (*storages.Conversation, error)
	MakeConversationMapper() mappers.Conversation
}

type Repository struct {
	Container Container
}
