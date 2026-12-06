package acp

import (
	"context"
	"fmt"

	acp "github.com/caelis-labs/acp-go-sdk"
)

func (c *Client) Prompt(ctx context.Context, content string) error {
	_, err := c.process.Connection.Prompt(
		ctx,
		acp.PromptRequest{
			SessionId: c.sessionID,
			Prompt: []acp.ContentBlock{
				acp.TextBlock(content),
			},
		},
	)
	if err != nil {
		return fmt.Errorf("send acp prompt: %w", err)
	}

	return nil
}

func (c *Client) Cancel(ctx context.Context) error {
	if err := c.process.Connection.Cancel(
		ctx,
		acp.CancelNotification{SessionId: c.sessionID},
	); err != nil {
		return fmt.Errorf("cancel acp prompt: %w", err)
	}

	return nil
}

func (c *Client) Shutdown(ctx context.Context) error {
	if err := c.process.Shutdown(ctx); err != nil {
		return fmt.Errorf("shut down acp client: %w", err)
	}

	return nil
}
