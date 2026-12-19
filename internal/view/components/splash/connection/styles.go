package connection

import (
	"poc/internal/view/styles"

	"charm.land/huh/v2"
	lip "charm.land/lipgloss/v2"
)

func formTheme(theme styles.Theme) huh.Theme {
	return huh.ThemeFunc(func(bool) *huh.Styles {
		formStyles := huh.ThemeBase(false)
		foregroundStrong := lip.Color(theme.Colors.ForegroundStrong)
		foreground := lip.Color(theme.Colors.Foreground)
		foregroundMuted := lip.Color(theme.Colors.ForegroundMuted)
		accent := lip.Color(theme.Colors.Accent)

		formStyles.Form.Base = lip.NewStyle().
			BorderStyle(lip.ThickBorder()).
			BorderLeft(true).
			BorderForeground(accent).
			PaddingLeft(1)
		formStyles.Group.Title = lip.NewStyle().
			Foreground(foregroundStrong).
			Bold(true)
		formStyles.Group.Description = lip.NewStyle().
			Foreground(foregroundMuted).
			MarginBottom(1)

		formStyles.Focused.Base = lip.NewStyle()
		formStyles.Focused.ErrorIndicator = lip.NewStyle().
			Foreground(accent).
			SetString(" *")
		formStyles.Focused.ErrorMessage = lip.NewStyle().
			Foreground(foregroundStrong)
		formStyles.Focused.TextInput.Cursor = lip.NewStyle().
			Foreground(foregroundStrong)
		formStyles.Focused.TextInput.CursorText = lip.NewStyle().
			Foreground(foregroundStrong)
		formStyles.Focused.TextInput.Placeholder = lip.NewStyle().
			Foreground(foregroundMuted)
		formStyles.Focused.TextInput.Prompt = lip.NewStyle().
			Foreground(foregroundStrong)
		formStyles.Focused.TextInput.Text = lip.NewStyle().
			Foreground(foreground)

		formStyles.Blurred = formStyles.Focused

		return formStyles
	})
}
