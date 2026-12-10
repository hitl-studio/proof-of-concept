package container

import (
	"context"
	"poc/internal/core/acp"
	"poc/internal/core/fs"
	"poc/internal/core/logger"
	"poc/internal/core/mcp"
	"poc/internal/data/storages"
	"poc/internal/presentation/app"
	"poc/internal/service/services"

	tea "charm.land/bubbletea/v2"
)

type Composition struct {
	appContext           context.Context
	program              *tea.Program
	fileSystem           *fs.Manager
	logger               *logger.Component
	graphStorage         *storages.SematicGraph
	conversationStorage  *storages.Conversation
	registryStorage      *storages.SemanticRegistry
	acpClient            *acp.Client
	mcpServer            *mcp.Server
	conversationService  *services.Conversation
	semanticGraphService *services.SemanticGraph
	projectService       *services.Project
}

func New(ctx context.Context) *Composition {
	return &Composition{
		appContext: ctx,
	}
}

// Scope

func (c *Composition) MakeProgram() *tea.Program {
	if c.program != nil {
		return c.program
	}

	model := app.New(c)
	c.program = tea.NewProgram(model)

	return c.program
}
