package status

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

func (model Model) View() string {
	styles := defaultStyles(model.Styles.Current())
	width := max(model.Width, 1)
	padding := min(2, max((width-1)/2, 0))
	contentWidth := width - 2*padding

	segments := make([]string, 0, len(model.Items)+1)
	if model.Message != "" {
		message := styles.message.Render(model.Message)
		if model.Indicator != "" {
			message = styles.background.Render(model.Indicator) +
				styles.background.Render(" ") + message
		}
		segments = append(segments, message)
	}

	for _, item := range model.Items {
		segments = append(segments, renderItem(item, styles))
	}

	separator := styles.separator.Render(" | ")
	content := strings.Join(segments, separator)
	status := renderItem(model.Status, styles)

	row := align(content, status, contentWidth, styles)
	spacing := styles.background.Render(strings.Repeat(" ", padding))
	border := styles.background.Render(strings.Repeat(" ", width))

	return strings.Join([]string{
		border,
		spacing + row + spacing,
		border,
	}, "\n")
}

func renderItem(item Item, styles Styles) string {
	if item.Label == "" && item.Value == "" {
		return ""
	}

	value := styles.value.Render(item.Value)
	if item.Label == "" {
		return value
	}

	return styles.label.Render(item.Label+" ") + value
}

func align(content, status string, width int, styles Styles) string {
	tail := styles.value.Render("…")
	if status == "" {
		content = ansi.Truncate(content, width, tail)
		spacing := width - ansi.StringWidth(content)
		return content + styles.background.Render(strings.Repeat(" ", spacing))
	}

	status = ansi.Truncate(status, width, tail)
	statusWidth := ansi.StringWidth(status)
	if statusWidth >= width {
		return status
	}

	contentWidth := max(width-statusWidth-1, 0)
	content = ansi.Truncate(content, contentWidth, tail)
	spacing := width - ansi.StringWidth(content) - statusWidth

	return content + styles.background.Render(strings.Repeat(" ", spacing)) + status
}
