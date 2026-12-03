package conversation

import (
	"context"
	"fmt"

	"poc/internal/data/entities"
	"poc/internal/domain/models"
)

func (r Repository) GetConversation(ctx context.Context) (models.Conversation, error) {
	storage, err := r.Container.MakeConversationStorage(ctx)
	if err != nil {
		return models.Conversation{}, fmt.Errorf("make conversation storage: %w", err)
	}

	messages, err := storage.GetMessages(ctx)
	if err != nil {
		return models.Conversation{}, fmt.Errorf("get conversation messages: %w", err)
	}

	conversation := entities.Conversation{Messages: messages}
	return r.Container.MakeConversationMapper().ToDomain(conversation), nil
}
