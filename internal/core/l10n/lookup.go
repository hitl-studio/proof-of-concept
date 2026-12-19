package l10n

func (c *Component) Text(key Key) string {
	return c.TextWithFallback(key, "")
}

func (c *Component) TextWithFallback(key Key, fallback string) string {
	if text, exists := c.lookup(c.language, key); exists {
		return text
	}

	if c.language != c.defaultLanguage {
		if text, exists := c.lookup(c.defaultLanguage, key); exists {
			return text
		}
	}

	return fallback
}

func (c *Component) lookup(language Language, key Key) (string, bool) {
	catalog, exists := c.catalogs[language]
	if !exists {
		return "", false
	}

	text, exists := catalog[key]
	return text, exists
}
