package router

import (
	"slices"

	tea "charm.land/bubbletea/v2"
)

func (c *Component) Push(model tea.Model) {
	assertPointerModel(model)
	c.stack = append(c.stack, model)
}

func (c *Component) Pop() (tea.Model, bool) {
	if len(c.stack) == 0 {
		return nil, false
	}

	last := len(c.stack) - 1
	model := c.stack[last]
	c.stack = c.stack[:last]

	return model, true
}

func (c *Component) Current() (tea.Model, bool) {
	if len(c.stack) == 0 {
		return nil, false
	}

	return c.stack[len(c.stack)-1], true
}

func (c *Component) Find(match func(tea.Model) bool) (tea.Model, bool) {
	index, exists := c.findIndex(match)
	if !exists {
		return nil, false
	}

	return c.stack[index], true
}

func (c *Component) findIndex(match func(tea.Model) bool) (int, bool) {
	if match == nil {
		return 0, false
	}

	for index := range slices.Backward(c.stack) {
		model := c.stack[index]
		if match(model) {
			return index, true
		}
	}

	return 0, false
}
