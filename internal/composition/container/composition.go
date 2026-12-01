package container

import (
	"poc/internal/core/fs"
	"poc/internal/core/storages/sqlite"
	"poc/internal/data/storages/graph"
	"poc/internal/presentation/app"

	tea "charm.land/bubbletea/v2"
)

type Composition struct {
	program             *tea.Program
	fileSystem          *fs.Manager
	graphStorage        *graph.DB
	conversationStorage *sqlite.DB
}

func New() *Composition {
	return &Composition{}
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
