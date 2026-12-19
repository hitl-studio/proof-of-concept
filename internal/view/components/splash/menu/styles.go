package menu

import (
	"poc/internal/view/styles"

	lip "charm.land/lipgloss/v2"
)

type Styles struct {
	item             lip.Style
	selected         lip.Style
	inactiveSelected lip.Style
}

func defaultStyles(theme styles.Theme) Styles {
	return Styles{
		item: lip.NewStyle().
			Foreground(lip.Color(theme.Colors.Foreground)),
		selected: lip.NewStyle().
			Foreground(lip.Color(theme.Colors.SelectionForeground)).
			Background(lip.Color(theme.Colors.Accent)).
			Bold(true),
		inactiveSelected: lip.NewStyle().
			Foreground(lip.Color(theme.Colors.SelectionInactiveForeground)).
			Background(lip.Color(theme.Colors.SelectionInactive)).
			Bold(true),
	}
}
