package status

import (
	"poc/internal/view/styles"

	lip "charm.land/lipgloss/v2"
)

type Styles struct {
	message      lip.Style
	label        lip.Style
	value        lip.Style
	separator    lip.Style
	connected    lip.Style
	disconnected lip.Style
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
		connected: lip.NewStyle().
			Foreground(lip.Color(theme.Colors.StatusForeground)).
			Background(lip.Color(theme.Colors.StatusConnectedBackground)).
			Padding(0, 1),
		disconnected: lip.NewStyle().
			Foreground(lip.Color(theme.Colors.StatusForeground)).
			Background(lip.Color(theme.Colors.StatusDisconnectedBackground)).
			Padding(0, 1),
	}
}
