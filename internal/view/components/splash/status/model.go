package status

import "poc/internal/view/styles"

type Item struct {
	Label string
	Value string
}

type Status struct {
	Label     string
	Value     string
	Connected bool
}

type Model struct {
	Width     int
	Indicator string
	Message   string
	Status    Status
	Items     []Item
	Styles    *styles.Provider
}
