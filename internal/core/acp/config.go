package acp

import (
	"context"
	"fmt"
	"slices"

	acp "github.com/caelis-labs/acp-go-sdk"
)

func (c *Client) ConfigOptions() []acp.SessionConfigOption {
	return slices.Clone(c.configOptions)
}

func (c *Client) SelectConfigOption(
	ctx context.Context,
	configID acp.SessionConfigId,
	valueID acp.SessionConfigValueId,
) error {
	response, err := c.process.Connection.SetSessionConfigOption(
		ctx,
		acp.SetSessionConfigOptionRequest{
			ValueId: &acp.SetSessionConfigOptionValueId{
				SessionId: c.sessionID,
				ConfigId:  configID,
				Value:     valueID,
			},
		},
	)
	if err != nil {
		return fmt.Errorf("select ACP session config option %q: %w", configID, err)
	}

	c.configOptions = response.ConfigOptions
	return nil
}
