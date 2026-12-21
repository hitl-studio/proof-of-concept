package status

import "poc/internal/view/styles"

type Item struct {
	Label string
	Value string
}

type Model struct {
	Width     int
	Indicator string
	Message   string
	Status    Item
	Items     []Item
	Styles    *styles.Provider
}
