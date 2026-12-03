package usecases

import (
	"context"

	"poc/internal/domain/models"
)

// GetConversation provides the current project conversation.
type GetConversation interface {
	// Get returns the current conversation.
	Get(ctx context.Context) (models.Conversation, error)
}
