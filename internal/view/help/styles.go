package help

import (
	bubbles_help "charm.land/bubbles/v2/help"
	lip "charm.land/lipgloss/v2"
)

func defaultStyles() bubbles_help.Styles {
	key := lip.NewStyle().
		Foreground(lip.Color("255")).
		Bold(true)

	description := lip.NewStyle().Foreground(lip.Color("245"))
	separator := lip.NewStyle().Foreground(lip.Color("240"))

	return bubbles_help.Styles{
		ShortKey:       key,
		ShortDesc:      description,
		ShortSeparator: separator,
		FullKey:        key,
		FullDesc:       description,
		FullSeparator:  separator,
		Ellipsis:       separator,
	}
}
