package conversation

import (
	"context"
	"poc/internal/domain/models"
)

func (uc UseCase) Send(ctx context.Context, content string) (<-chan models.Message, error) {
	return uc.Container.MakeConversationService().Send(ctx, content)
}
