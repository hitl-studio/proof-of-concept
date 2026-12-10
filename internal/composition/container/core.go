package container

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	client "github.com/caelis-labs/acp-go-sdk"
	"github.com/caelis-labs/acp-go-sdk/transport/stdio"
	server "github.com/modelcontextprotocol/go-sdk/mcp"

	"poc/internal/core/acp"
	"poc/internal/core/fs"
	"poc/internal/core/fs/tools"
	"poc/internal/core/logger"
	"poc/internal/core/mcp"
	"poc/internal/core/storages/file"
	"poc/internal/core/storages/sqlite"
)

const (
	acpAgentExecutablePath = "/opt/homebrew/bin/codex-acp"
	codexExecutablePath    = "/opt/homebrew/bin/codex"
	loggerStorageName      = "system.log"
	acpClientName          = "poc"
	acpClientVersion       = "0.0.0"
	mcpServerName          = "poc"
	mcpServerVersion       = "0.0.0"
	mcpServerAddress       = "127.0.0.1:0"
	mcpServerEndpointPath  = "/mcp"
)

// Scope

func (c *Composition) MakeFileManager() *fs.Manager {
	if c.fileSystem != nil {
		return c.fileSystem
	}

	c.fileSystem = &fs.Manager{}
	return c.fileSystem
}

func (c *Composition) MakeLogger() (*logger.Component, error) {
	if c.logger != nil {
		return c.logger, nil
	}

	storage, err := c.MakeFileStorage(stateDirectoryName, loggerStorageName)
	if err != nil {
		return nil, fmt.Errorf("make logger file storage: %w", err)
	}

	component, err := logger.New(
		c.appContext,
		logger.Config{
			Path:        storage.Path,
			Permissions: storage.Permissions,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("make logger: %w", err)
	}

	c.logger = component
	return c.logger, nil
}

func (c *Composition) MakeMcpServer() (*mcp.Server, error) {
	if c.mcpServer != nil {
		return c.mcpServer, nil
	}

	server, err := mcp.StartServer(
		c.appContext,
		c,
		mcp.Config{
			Address:      mcpServerAddress,
			EndpointPath: mcpServerEndpointPath,
			Implementation: &server.Implementation{
				Name:    mcpServerName,
				Version: mcpServerVersion,
			},
		},
	)
	if err != nil {
		return nil, fmt.Errorf("start mcp server: %w", err)
	}

	c.mcpServer = server
	return c.mcpServer, nil
}

func (c *Composition) MakeAcpClient() (*acp.Client, error) {
	if c.acpClient != nil {
		return c.acpClient, nil
	}

	projectRoot, err := c.MakeFileManager().CurrentDirectory()
	if err != nil {
		return nil, fmt.Errorf("get project root: %w", err)
	}
	mcpServer, err := c.MakeMcpServer()
	if err != nil {
		return nil, fmt.Errorf("make mcp server: %w", err)
	}

	config := acp.Config{
		Command: stdio.Command{
			Executable: acpAgentExecutablePath,
			Dir:        projectRoot,
			Env: append(
				os.Environ(),
				"CODEX_PATH="+codexExecutablePath,
			),
			Stderr: os.Stderr,
		},
		ClientInfo: &client.Implementation{
			Name:    acpClientName,
			Version: acpClientVersion,
		},
		MCPServers: []client.McpServer{
			{
				Http: &client.McpServerHttpInline{
					Headers: []client.HttpHeader{},
					Name:    mcpServerName,
					Type:    "http",
					Url:     mcpServer.URL(),
				},
			},
		},
	}

	client, err := acp.StartClient(
		c.appContext,
		c,
		config,
	)
	if err != nil {
		return nil, fmt.Errorf("start acp client: %w", err)
	}

	c.acpClient = client
	return c.acpClient, nil
}

// Transient

func (c *Composition) MakeListTool() tools.List {
	return tools.NewList(
		c,
		tools.ListConfig{
			ExcludedPaths: []string{
				stateDirectoryName,
				versionControlDirectoryName,
			},
		},
	)
}

func (c *Composition) MakeReadTool() tools.Read {
	return tools.NewRead(
		c,
		tools.ReadConfig{
			MaxFileSize: projectMaxTextFileSize,
		},
	)
}

func (c *Composition) MakeSearchTool() tools.Search {
	return tools.NewSearch(
		c,
		tools.SearchConfig{
			ExcludedPaths: []string{
				stateDirectoryName,
				versionControlDirectoryName,
			},
			MaxFileSize:          projectMaxTextFileSize,
			DefaultSearchResults: projectDefaultSearchResults,
			MaximumSearchResults: projectMaximumSearchResults,
		},
	)
}

func (c *Composition) MakeFileStorage(
	directoryName string,
	storageName string,
) (*file.Storage, error) {

	fs := c.MakeFileManager()
	path, err := fs.CreateDirectoryInCwd(directoryName, 0o700)

	if err != nil {
		return nil, fmt.Errorf("create directory in cwd: %w", err)
	}

	path = filepath.Join(path, storageName)
	absolutePath, err := filepath.Abs(path)

	storage, err := file.Open(c, absolutePath, 0o700)

	if err != nil {
		return nil, fmt.Errorf("open file storage: %w", err)
	}

	return storage, nil
}

func (c *Composition) MakeSQLiteStorage(
	ctx context.Context,
	directoryName string,
	storageName string,
	schemaPath string,
) (*sqlite.DB, error) {

	fs := c.MakeFileManager()
	path, err := fs.CreateDirectoryInCwd(directoryName, 0o700)

	if err != nil {
		return nil, fmt.Errorf("create directory in cwd: %w", err)
	}

	path = filepath.Join(path, storageName)
	absolutePath, err := filepath.Abs(path)

	if err != nil {
		return nil, fmt.Errorf("resolve sqlite path: %w", err)
	}

	absolutePath = filepath.Clean(absolutePath)
	storage, err := sqlite.Open(ctx, absolutePath)

	if err != nil {
		return nil, fmt.Errorf("open sqlite file: %w", err)
	}

	if err := storage.ApplySchema(ctx, schemaPath); err != nil {
		_ = storage.Close()
		return nil, fmt.Errorf("apply conversation storage schema: %w", err)
	}

	return storage, nil
}
