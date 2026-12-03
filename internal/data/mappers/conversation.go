package mappers

import (
	"poc/internal/data/entities"
	"poc/internal/domain/models"
)

type Conversation struct{}

func (c Conversation) ToDomain(conversation entities.Conversation) models.Conversation {
	messages := make([]models.Message, 0, len(conversation.Messages))
	for _, message := range conversation.Messages {
		messages = append(messages, models.Message{
			ID:      message.ID,
			Author:  models.MessageAuthor(message.Author),
			Content: message.Content,
			State:   models.MessageState(message.State),
		})
	}

	return models.Conversation{Messages: messages}
}

func (c Conversation) ToEntity(message models.Message) entities.Message {
	return entities.Message{
		ID:      message.ID,
		Author:  string(message.Author),
		Content: message.Content,
		State:   string(message.State),
	}
}
