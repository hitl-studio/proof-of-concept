package spinner

import (
	"poc/internal/view/styles"

	lip "charm.land/lipgloss/v2"
)

func defaultStyle(theme styles.Theme) lip.Style {
	return lip.NewStyle().Foreground(lip.Color(theme.Colors.ForegroundStrong))
}
