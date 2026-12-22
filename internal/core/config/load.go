package config

import (
	"fmt"
	"io/fs"

	"poc/internal/resources"

	"go.yaml.in/yaml/v4"
)

const applicationPath = "config/application.yaml"

func loadValues() (map[string]any, error) {
	data, err := fs.ReadFile(resources.Bundle, applicationPath)
	if err != nil {
		return nil, fmt.Errorf("read %q: %w", applicationPath, err)
	}

	var values map[string]any
	if err := yaml.Unmarshal(data, &values); err != nil {
		return nil, fmt.Errorf("decode %q: %w", applicationPath, err)
	}
	if len(values) == 0 {
		return nil, fmt.Errorf("%q is empty", applicationPath)
	}

	return values, nil
}
