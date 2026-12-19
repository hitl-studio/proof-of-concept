package header

import "poc/internal/view/styles"

type Model struct {
	Width       int
	Logo        string
	CompactLogo string
	Version     string
	Tagline     string
	Styles      *styles.Provider
}
