package header

import (
	"strings"

	lip "charm.land/lipgloss/v2"
)

func (model Model) View() string {
	styles := defaultStyles(model.Styles.Current())
	width := max(model.Width, 1)
	header := logoView(model, styles, width)
	tagline := styles.tagline.
		Width(width).
		Align(lip.Left).
		Render(model.Tagline)
	separator := styles.separator.Render(strings.Repeat("─", width))

	return lip.JoinVertical(
		lip.Left,
		header,
		"",
		tagline,
		"",
		separator,
	)
}

func logoView(model Model, styles Styles, width int) string {
	version := model.Version
	if version != "" && !strings.HasPrefix(version, "v") {
		version = "v" + version
	}

	logoLines := strings.Split(strings.TrimSpace(model.Logo), "\n")
	for index := range logoLines {
		logoLines[index] = strings.TrimSpace(logoLines[index])
	}

	lastLine := len(logoLines) - 1
	lastLineView := styles.logo.Render(logoLines[lastLine])
	if version != "" {
		lastLineView += "  " + styles.version.Render(version)
	}

	header := lastLineView
	if lastLine > 0 {
		header = styles.logo.Render(strings.Join(logoLines[:lastLine], "\n")) +
			"\n" + lastLineView
	}
	if lip.Width(header) <= width {
		return header
	}

	compactLogo := styles.logo.Render(model.CompactLogo)
	if version == "" {
		return compactLogo
	}

	return lip.JoinHorizontal(
		lip.Bottom,
		compactLogo,
		"  ",
		styles.version.Render(version),
	)
}
