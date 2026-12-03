package conversation

import (
	"context"
	"fmt"

	"poc/internal/domain/models"
)

func (r Repository) SaveMessage(ctx context.Context, message models.Message) error {
	storage, err := r.Container.MakeConversationStorage(ctx)
	if err != nil {
		return fmt.Errorf("make conversation storage: %w", err)
	}

	entity := r.Container.MakeConversationMapper().ToEntity(message)
	if err := storage.UpsertMessage(ctx, entity); err != nil {
		return fmt.Errorf("save conversation message: %w", err)
	}

	return nil
}
