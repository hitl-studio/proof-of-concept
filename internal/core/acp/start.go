package acp

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	acp "github.com/caelis-labs/acp-go-sdk"
	io "github.com/caelis-labs/acp-go-sdk/transport/stdio"
)

func StartClient(
	ctx context.Context,
	container Container,
	config Config,
) (*Client, error) {

	if config.Command.Executable == "" {
		return nil, errors.New("acp agent executable is empty")
	}
	if !filepath.IsAbs(config.Command.Dir) {
		return nil, fmt.Errorf(
			"acp agent working directory %q is not absolute",
			config.Command.Dir,
		)
	}

	logger, err := container.MakeLogger()
	if err != nil {
		return nil, fmt.Errorf("make logger: %w", err)
	}

	connectionOptions := acp.DefaultConnectionOptions()
	connectionOptions.Logger = logger.WithComponent("acp")

	process, err := io.StartClient(
		ctx,
		container.MakeAcpRouter(),
		config.Command,
		connectionOptions,
	)
	if err != nil {
		return nil, fmt.Errorf("start acp client: %w", err)
	}

	initializeResponse, err := process.Connection.Initialize(
		ctx,
		acp.InitializeRequest{
			ProtocolVersion: acp.ProtocolVersion(acp.WireProtocolVersion),
			ClientInfo:      config.ClientInfo,
		},
	)
	if err != nil {
		return nil, closeProcess(process, fmt.Errorf("initialize acp client: %w", err))
	}
	if initializeResponse.ProtocolVersion != acp.ProtocolVersion(acp.WireProtocolVersion) {
		return nil, closeProcess(
			process,
			fmt.Errorf(
				"unsupported acp protocol version %d",
				initializeResponse.ProtocolVersion,
			),
		)
	}

	mcpServers := config.MCPServers
	if mcpServers == nil {
		mcpServers = []acp.McpServer{}
	}

	session, err := process.Connection.NewSession(
		ctx,
		acp.NewSessionRequest{
			Cwd:        config.Command.Dir,
			McpServers: mcpServers,
		},
	)
	if err != nil {
		return nil, closeProcess(process, fmt.Errorf("create acp session: %w", err))
	}

	return &Client{
		process:       process,
		sessionID:     session.SessionId,
		configOptions: session.ConfigOptions,
	}, nil
}

func closeProcess(process *io.ClientProcess, cause error) error {
	return errors.Join(cause, process.Close())
}
