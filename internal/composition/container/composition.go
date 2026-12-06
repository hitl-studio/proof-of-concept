package container

import (
	"context"
	"poc/internal/core/acp"
	"poc/internal/core/fs"
	"poc/internal/data/storages"
	"poc/internal/presentation/app"
	"poc/internal/service/services"

	tea "charm.land/bubbletea/v2"
)

type Composition struct {
	appContext          context.Context
	program             *tea.Program
	fileSystem          *fs.Manager
	graphStorage        *storages.SematicGraph
	conversationStorage *storages.Conversation
	registryStorage     *storages.SemanticRegistry
	acpClient           *acp.Client
	conversationService *services.Conversation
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
