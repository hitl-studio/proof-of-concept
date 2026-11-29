package container

import (
	"poc/internal/presentation/app"

	tea "charm.land/bubbletea/v2"
)

type Composition struct {
	program *tea.Program
}

func New() *Composition {
	return &Composition{}
}

func (c *Composition) MakeProgram() *tea.Program {
	if c.program != nil {
		return c.program
	}

	model := app.New(c)
	c.program = tea.NewProgram(model)

	return c.program
}
