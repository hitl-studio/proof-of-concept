package router

import tea "charm.land/bubbletea/v2"

func (c *Component) Send(msg tea.Msg) (tea.Model, tea.Cmd) {
	index, exists := c.destinationIndex(msg)
	if !exists {
		return nil, nil
	}

	model := c.stack[index]
	updated, cmd := model.Update(msg)
	assertSameModel(model, updated)

	return model, cmd
}

func (c *Component) destinationIndex(msg tea.Msg) (int, bool) {
	route, routed := msg.(MessageRoute)
	if !routed {
		if len(c.stack) == 0 {
			return 0, false
		}

		return len(c.stack) - 1, true
	}

	return c.findIndex(func(model tea.Model) bool {
		destination, exists := model.(DestinationModel)
		return exists && destination.RouteID() == route.DestinationID()
	})
}
