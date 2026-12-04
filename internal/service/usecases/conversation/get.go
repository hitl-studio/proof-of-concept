package conversation

import (
	"context"
	"poc/internal/domain/models"
)

func (uc UseCase) Get(ctx context.Context) (models.Conversation, error) {
	return uc.Container.MakeConversationRepository().GetConversation(ctx)
}
