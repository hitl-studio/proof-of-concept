package panel

import (
	lip "charm.land/lipgloss/v2"
)

type Styles struct {
	panel        lip.Style
	focusedPanel lip.Style
}

func defaultStyles() Styles {
	base := lip.NewStyle().BorderStyle(lip.RoundedBorder())
	regular := base.BorderForeground(lip.Color("238"))
	focused := base.BorderForeground(lip.Color("63"))

	return Styles{
		panel:        regular,
		focusedPanel: focused,
	}
}
