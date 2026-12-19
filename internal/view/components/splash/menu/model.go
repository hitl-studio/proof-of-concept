package menu

import "poc/internal/view/styles"

type Item struct {
	Label    string
	Selected bool
}

type Model struct {
	Width  int
	Active bool
	Items  []Item
	Styles *styles.Provider
}
