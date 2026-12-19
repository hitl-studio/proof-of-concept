package header

import (
	"poc/internal/view/styles"

	lip "charm.land/lipgloss/v2"
)

type Styles struct {
	logo      lip.Style
	version   lip.Style
	tagline   lip.Style
	separator lip.Style
}

func defaultStyles(theme styles.Theme) Styles {
	return Styles{
		logo: lip.NewStyle().
			Foreground(lip.Color(theme.Colors.ForegroundStrong)).
			Bold(true),
		version: lip.NewStyle().
			Foreground(lip.Color(theme.Colors.ForegroundMuted)),
		tagline: lip.NewStyle().
			Foreground(lip.Color(theme.Colors.ForegroundMuted)),
		separator: lip.NewStyle().
			Foreground(lip.Color(theme.Colors.Border)),
	}
}
