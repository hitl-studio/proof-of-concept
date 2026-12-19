package status

import (
	"poc/internal/view/styles"

	lip "charm.land/lipgloss/v2"
)

type Styles struct {
	message   lip.Style
	label     lip.Style
	value     lip.Style
	separator lip.Style
}

func defaultStyles(theme styles.Theme) Styles {
	return Styles{
		message: lip.NewStyle().
			Foreground(lip.Color(theme.Colors.ForegroundStrong)),
		label: lip.NewStyle().
			Foreground(lip.Color(theme.Colors.ForegroundMuted)),
		value: lip.NewStyle().
			Foreground(lip.Color(theme.Colors.ForegroundStrong)),
		separator: lip.NewStyle().
			Foreground(lip.Color(theme.Colors.Border)),
	}
}
