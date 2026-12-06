package conversation

import (
	"context"
	"fmt"

	"github.com/caelis-labs/acp-go-sdk"
)

func (c Controller) SessionUpdate(
	ctx context.Context,
	notification acp.SessionNotification,
) error {
	chunk := notification.Update.AgentMessageChunk
	if chunk == nil || chunk.Content.Text == nil {
		return nil
	}

	if err := c.Container.
		MakeConversationService().
		AppendContent(ctx, chunk.Content.Text.Text); err != nil {
		return fmt.Errorf("append conversation content: %w", err)
	}

	return nil
}
