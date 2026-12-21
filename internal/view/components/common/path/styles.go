package path

import (
	"poc/internal/view/styles"

	lip "charm.land/lipgloss/v2"
)

type Styles struct {
	path   lip.Style
	branch lip.Style
}

func defaultStyles(theme styles.Theme) Styles {
	return Styles{
		path: lip.NewStyle().
			Foreground(lip.Color(theme.Colors.ForegroundMuted)),
		branch: lip.NewStyle().
			Foreground(lip.Color(theme.Colors.ForegroundStrong)),
	}
}
