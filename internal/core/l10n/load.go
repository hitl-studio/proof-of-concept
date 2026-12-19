package l10n

import (
	"fmt"
	"io/fs"
	"path"
	"poc/internal/resources"

	"go.yaml.in/yaml/v4"
)

const (
	resourcesRoot = "l10n"
)

func loadCatalogs() (Catalogs, error) {
	catalogs := make(Catalogs)

	err := fs.WalkDir(
		resources.Bundle,
		resourcesRoot,
		func(resourcePath string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() || !isYAML(resourcePath) {
				return nil
			}

			data, err := fs.ReadFile(resources.Bundle, resourcePath)
			if err != nil {
				return fmt.Errorf("read %q: %w", resourcePath, err)
			}

			var source Catalogs
			if err := yaml.Unmarshal(data, &source); err != nil {
				return fmt.Errorf("decode %q: %w", resourcePath, err)
			}

			if err := mergeCatalogs(catalogs, source, resourcePath); err != nil {
				return err
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return catalogs, nil
}

func mergeCatalogs(
	destination Catalogs,
	source Catalogs,
	resourcePath string,
) error {
	for language, sourceCatalog := range source {
		destinationCatalog, exists := destination[language]
		if !exists {
			destinationCatalog = make(Catalog)
			destination[language] = destinationCatalog
		}

		for key, text := range sourceCatalog {
			if _, exists := destinationCatalog[key]; exists {
				return fmt.Errorf(
					"duplicate key %q for language %q in %q",
					key,
					language,
					resourcePath,
				)
			}

			destinationCatalog[key] = text
		}
	}

	return nil
}

func isYAML(resourcePath string) bool {
	extension := path.Ext(resourcePath)
	return extension == ".yaml" || extension == ".yml"
}
