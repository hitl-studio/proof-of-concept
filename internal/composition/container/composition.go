package container

import (
	"context"
	"poc/internal/composition/boot"
	"poc/internal/core"
	"poc/internal/core/fs"
	"poc/internal/core/mcp"
	"poc/internal/data/storages"
	"poc/internal/navigation"
	"poc/internal/presentation"
	"poc/internal/service/services"
	"poc/internal/view/styles"

	tea "charm.land/bubbletea/v2"
)

type Composition struct {
	// Root
	appContext context.Context
	program    *tea.Program

	// Core
	applicationConfig *core.Config
	fileSystem        *fs.Manager
	localization      *core.L10n
	logger            *core.Logger
	mcpServer         *mcp.Server

	// Data
	graphStorage        *storages.SematicGraph
	conversationStorage *storages.Conversation
	registryStorage     *storages.SemanticRegistry
	settingsStorage     *storages.Settings

	// Service
	acpService           *services.ACP
	conversationService  *services.Conversation
	semanticGraphService *services.SemanticGraph
	projectService       *services.Project

	// Navigation
	navigationRouter *navigation.Router

	// Presentation
	appModule    *presentation.App
	splashModule *presentation.Splash

	//View
	stylesProvider *styles.Provider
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

	appModule := c.MakeAppModule()
	c.program = tea.NewProgram(appModule)

	return c.program
}

// Transient

func (c *Composition) MakeConfigurator() boot.Configurator {
	return boot.Configurator{
		Container: c,
	}
}
