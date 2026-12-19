package help

import (
	"poc/internal/view/styles"

	"charm.land/bubbles/v2/help"
	lip "charm.land/lipgloss/v2"
)

func defaultStyles(theme styles.Theme) help.Styles {
	key := lip.NewStyle().
		Foreground(lip.Color(theme.Colors.ForegroundStrong)).
		Bold(true)
	description := lip.NewStyle().
		Foreground(lip.Color(theme.Colors.ForegroundMuted))
	separator := lip.NewStyle().
		Foreground(lip.Color(theme.Colors.Border))

	return help.Styles{
		ShortKey:       key,
		ShortDesc:      description,
		ShortSeparator: separator,
		FullKey:        key,
		FullDesc:       description,
		FullSeparator:  separator,
		Ellipsis:       separator,
	}
}
