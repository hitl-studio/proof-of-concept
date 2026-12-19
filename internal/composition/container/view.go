package container

import "poc/internal/view/styles"

// Scope

func (c *Composition) MakeStylesProvider() *styles.Provider {
	if c.stylesProvider != nil {
		return c.stylesProvider
	}

	c.stylesProvider = &styles.Provider{}
	return c.stylesProvider
}
