package l10n

import (
	"fmt"
)

type Language = string
type Key = string
type Catalog = map[Key]string
type Catalogs = map[Language]Catalog

type Config struct {
	Language        Language
	DefaultLanguage Language
}

type Component struct {
	language        Language
	defaultLanguage Language
	catalogs        Catalogs
}

func New(config Config) (*Component, error) {
	catalogs, err := loadCatalogs()
	if err != nil {
		return nil, fmt.Errorf("load localization catalogs: %w", err)
	}

	return &Component{
		language:        config.Language,
		defaultLanguage: config.DefaultLanguage,
		catalogs:        catalogs,
	}, nil
}

func (c *Component) SetLanguage(language Language) {
	c.language = language
}
