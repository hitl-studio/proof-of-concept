package conversation

import (
	"context"

	"github.com/caelis-labs/acp-go-sdk"
)

func (c Controller) RequestPermission(
	ctx context.Context,
	request acp.RequestPermissionRequest,
) (acp.RequestPermissionResponse, error) {

	return acp.RequestPermissionResponse{
		Outcome: acp.NewRequestPermissionOutcomeCancelled(),
	}, nil
}
