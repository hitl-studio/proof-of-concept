package acp

import (
	"fmt"

	"poc/internal/domain/models"

	"github.com/caelis-labs/acp-go-sdk"
)

func (m Mapper) ToDomain(
	options []acp.SessionConfigOption,
) (models.ACPModelOptions, error) {

	var result models.ACPModelOptions
	modelFound := false
	reasoningFound := false

	for _, option := range options {

		if option.Select == nil || option.Select.Category == nil {
			continue
		}

		switch *option.Select.Category {
		case acp.SessionConfigOptionCategoryModel:
			if modelFound {
				return models.ACPModelOptions{}, fmt.Errorf(
					"ACP session has multiple model configuration options",
				)
			}

			mapped, err := mapOptions(*option.Select)
			if err != nil {
				return models.ACPModelOptions{}, fmt.Errorf(
					"map ACP model options: %w",
					err,
				)
			}
			result.Models = mapped
			modelFound = true

		case acp.SessionConfigOptionCategoryThoughtLevel:
			if reasoningFound {
				return models.ACPModelOptions{}, fmt.Errorf(
					"ACP session has multiple reasoning configuration options",
				)
			}

			mapped, err := mapOptions(*option.Select)
			if err != nil {
				return models.ACPModelOptions{}, fmt.Errorf(
					"map ACP reasoning options: %w",
					err,
				)
			}
			result.Reasoning = mapped
			reasoningFound = true
		}
	}

	return result, nil
}

func mapOptions(option acp.SessionConfigOptionSelect) (models.ACPOptions, error) {
	values, err := flattenOptions(option.Options)
	if err != nil {
		return models.ACPOptions{}, err
	}

	options := make([]models.ACPOption, 0, len(values))
	for _, value := range values {
		description := ""
		if value.Description != nil {
			description = *value.Description
		}

		options = append(options, models.ACPOption{
			ID:          string(value.Value),
			Name:        value.Name,
			Description: description,
		})
	}

	return models.ACPOptions{
		CurrentID: string(option.CurrentValue),
		Options:   options,
	}, nil
}

func flattenOptions(
	options acp.SessionConfigSelectOptions,
) ([]acp.SessionConfigSelectOption, error) {
	switch {
	case options.Ungrouped != nil && options.Grouped != nil:
		return nil, fmt.Errorf("ACP select options have multiple variants")

	case options.Ungrouped != nil:
		return []acp.SessionConfigSelectOption(*options.Ungrouped), nil

	case options.Grouped != nil:
		var result []acp.SessionConfigSelectOption
		for _, group := range *options.Grouped {
			result = append(result, group.Options...)
		}
		return result, nil

	default:
		return nil, fmt.Errorf("ACP select options have no variant")
	}
}
