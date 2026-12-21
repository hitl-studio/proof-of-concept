package status

import (
	"poc/internal/view/styles"

	lip "charm.land/lipgloss/v2"
)

type Styles struct {
	background   lip.Style
	message      lip.Style
	label        lip.Style
	value        lip.Style
	separator    lip.Style
}

func defaultStyles(theme styles.Theme) Styles {
	background := lip.NewStyle().
		Background(lip.Color(theme.Colors.StatusBarBackground))

	return Styles{
		background: background,
		message: background.
			Foreground(lip.Color(theme.Colors.ForegroundStrong)),
		label: background.
			Foreground(lip.Color(theme.Colors.ForegroundMuted)),
		value: background.
			Foreground(lip.Color(theme.Colors.ForegroundStrong)),
		separator: background.
			Foreground(lip.Color(theme.Colors.Border)),
	}
}
