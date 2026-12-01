package repositories

import (
	"context"
	"poc/internal/core/storages/sqlite"
	"poc/internal/domain/models"
)

type ConversationContainer interface {
	MakeConversationStorage(ctx context.Context) (*sqlite.DB, error)
}

type Conversation struct {
	Container ConversationContainer
}

func (c Conversation) GetConversation(ctx context.Context) (models.Conversation, error) {
	return models.Conversation{}, nil
}

func (c Conversation) SaveMessage(ctx context.Context, message models.Message) error {
	return nil
}

func (c Conversation) ClearConversation(ctx context.Context) error {
	return nil
}
