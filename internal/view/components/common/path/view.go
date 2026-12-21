package path

import "github.com/charmbracelet/x/ansi"

func (model Model) View() string {
	if model.Path == "" {
		return ""
	}

	styles := defaultStyles(model.Styles.Current())
	line := styles.path.Render("> " + model.Path)
	if model.Branch != "" {
		line += styles.path.Render(" (") + styles.branch.Render(model.Branch) + styles.path.Render(")")
	}

	return ansi.Truncate(line, max(model.Width, 1), "…")
}
