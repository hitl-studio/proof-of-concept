package conversation

import (
	"context"
	"fmt"
)

func (r Repository) ClearConversation(ctx context.Context) error {
	storage, err := r.Container.MakeConversationStorage(ctx)
	if err != nil {
		return fmt.Errorf("make conversation storage: %w", err)
	}

	if err := storage.DeleteAllMessages(ctx); err != nil {
		return fmt.Errorf("clear conversation: %w", err)
	}

	return nil
}
