package reasoning

import (
	"fmt"
	"strings"

	lip "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func (m *Model) View() string {
	m.group.Title(m.titleWithCounter())
	return m.Form.View()
}

func (m *Model) titleWithCounter() string {
	total := len(m.optionIDs)
	if total == 0 {
		return m.title
	}

	counter := fmt.Sprintf("[%d/%d]", m.position(), total)
	innerWidth := max(m.width-2, 1)
	if innerWidth <= lip.Width(counter)+1 {
		return ansi.Truncate(m.title, innerWidth, "…")
	}

	title := ansi.Truncate(m.title, innerWidth-lip.Width(counter)-1, "…")
	gap := innerWidth - lip.Width(title) - lip.Width(counter)
	return title + strings.Repeat(" ", gap) + counter
}
