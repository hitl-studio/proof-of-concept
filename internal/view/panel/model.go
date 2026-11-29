package panel

type Model struct {
	Title   string
	Content string
	Width   int
	Height  int
	Focused bool
	Styles  Styles
}

func New(title string) Model {
	return Model{
		Title:  title,
		Styles: defaultStyles(),
	}
}

func (m *Model) SetContent(content string) {
	m.Content = content
}

func (m *Model) SetSize(width, height int) {
	m.Width = width
	m.Height = height
}

func (m *Model) SetFocused(focused bool) {
	m.Focused = focused
}
