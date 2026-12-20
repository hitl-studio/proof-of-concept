package status

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

func (model Model) View() string {
	styles := defaultStyles(model.Styles.Current())

	segments := make([]string, 0, len(model.Items)+1)
	if model.Message != "" {
		message := styles.message.Render(model.Message)
		if model.Indicator != "" {
			message = model.Indicator + " " + message
		}
		segments = append(segments, message)
	}
	for _, item := range model.Items {
		segments = append(segments, renderItem(item, styles))
	}

	separator := styles.separator.Render(" | ")
	content := strings.Join(segments, separator)
	status := renderStatus(model.Status, styles)

	return align(content, status, max(model.Width, 1))
}

func renderItem(item Item, styles Styles) string {
	if item.Label == "" && item.Value == "" {
		return ""
	}

	value := styles.value.Render(item.Value)
	if item.Label == "" {
		return value
	}

	return styles.label.Render(item.Label) + " " + value
}

func renderStatus(status Status, styles Styles) string {
	if status.Label == "" && status.Value == "" {
		return ""
	}
	if status.Value == "" {
		return styles.label.Render(status.Label)
	}

	style := styles.disconnected
	if status.Connected {
		style = styles.connected
	}
	value := style.Render(status.Value)
	if status.Label == "" {
		return value
	}

	return styles.label.Render(status.Label) + " " + value
}

func align(content, status string, width int) string {
	if status == "" {
		return ansi.Truncate(content, width, "…")
	}

	status = ansi.Truncate(status, width, "…")
	statusWidth := ansi.StringWidth(status)
	if statusWidth >= width {
		return status
	}

	contentWidth := max(width-statusWidth-1, 0)
	content = ansi.Truncate(content, contentWidth, "…")
	spacing := width - ansi.StringWidth(content) - statusWidth

	return content + strings.Repeat(" ", spacing) + status
}
