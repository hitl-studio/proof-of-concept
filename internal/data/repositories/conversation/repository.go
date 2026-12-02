package conversation

import (
	"context"
	"poc/internal/core/storages/sqlite"
	"poc/internal/domain/models"
)

type Container interface {
	MakeConversationStorage(ctx context.Context) (*sqlite.DB, error)
}

type Repository struct {
	Container Container
}

func (r Repository) GetConversation(ctx context.Context) (models.Conversation, error) {
	return models.Conversation{}, nil
}

func (r Repository) SaveMessage(ctx context.Context, message models.Message) error {
	return nil
}

func (r Repository) ClearConversation(ctx context.Context) error {
	return nil
}
