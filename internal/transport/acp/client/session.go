package client

import (
	"context"

	"github.com/caelis-labs/acp-go-sdk"
)

func (r Router) SessionUpdate(
	ctx context.Context,
	notification acp.SessionNotification,
) error {

	controller := r.Container.MakeAcpConversationController()
	return controller.SessionUpdate(ctx, notification)
}
