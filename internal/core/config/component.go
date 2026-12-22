package config

import "fmt"

type Component struct {
	values map[string]any
}

func New() (*Component, error) {
	values, err := loadValues()
	if err != nil {
		return nil, fmt.Errorf("load application configuration: %w", err)
	}

	return &Component{values: values}, nil
}
