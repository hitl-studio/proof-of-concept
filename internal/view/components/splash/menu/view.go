package menu

import "strings"

func (model Model) View() string {
	styles := defaultStyles(model.Styles.Current())
	rows := make([]string, 0, len(model.Items))
	for _, item := range model.Items {
		prefix := "  "
		style := styles.item

		switch {
		case item.Selected && !model.Active:
			prefix = "› "
			style = styles.inactiveSelected
		case item.Selected:
			prefix = "› "
			style = styles.selected
		}

		rows = append(
			rows,
			style.Width(max(model.Width, 1)).Render(prefix+item.Label),
		)
	}

	return strings.Join(rows, "\n")
}
