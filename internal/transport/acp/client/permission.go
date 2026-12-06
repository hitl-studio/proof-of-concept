package client

import (
	"context"

	"github.com/caelis-labs/acp-go-sdk"
)

func (r Router) RequestPermission(
	ctx context.Context,
	request acp.RequestPermissionRequest,
) (acp.RequestPermissionResponse, error) {

	controller := r.Container.MakeAcpConversationController()
	return controller.RequestPermission(ctx, request)
}
