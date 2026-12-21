package path

import "poc/internal/view/styles"

type Model struct {
	Width  int
	Path   string
	Branch string
	Styles *styles.Provider
}
