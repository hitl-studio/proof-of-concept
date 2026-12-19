package acp

import (
	"context"
	"fmt"

	"poc/internal/domain/models"

	"github.com/caelis-labs/acp-go-sdk"
)

func (s *Service) ModelOptions() (models.ACPModelOptions, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.client == nil {
		return models.ACPModelOptions{}, ErrClientNotStarted
	}

	options, err := s.Container.
		MakeACPMapper().
		ToDomain(s.client.ConfigOptions())
	if err != nil {
		return models.ACPModelOptions{}, fmt.Errorf("map ACP model options: %w", err)
	}

	return options, nil
}

func (s *Service) SelectModel(
	ctx context.Context,
	modelID string,
) (models.ACPModelOptions, error) {
	options, err := s.selectOption(
		ctx,
		acp.SessionConfigOptionCategoryModel,
		modelID,
	)
	if err != nil {
		return models.ACPModelOptions{}, fmt.Errorf(
			"select ACP model %q: %w",
			modelID,
			err,
		)
	}

	return options, nil
}

func (s *Service) SelectReasoning(
	ctx context.Context,
	reasoningID string,
) (models.ACPModelOptions, error) {
	options, err := s.selectOption(
		ctx,
		acp.SessionConfigOptionCategoryThoughtLevel,
		reasoningID,
	)
	if err != nil {
		return models.ACPModelOptions{}, fmt.Errorf(
			"select ACP reasoning %q: %w",
			reasoningID,
			err,
		)
	}

	return options, nil
}

func (s *Service) selectOption(
	ctx context.Context,
	category acp.SessionConfigOptionCategory,
	valueID string,
) (models.ACPModelOptions, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.client == nil {
		return models.ACPModelOptions{}, ErrClientNotStarted
	}

	configID, err := findConfigID(s.client.ConfigOptions(), category)
	if err != nil {
		return models.ACPModelOptions{}, err
	}
	if err := s.client.SelectConfigOption(
		ctx,
		configID,
		acp.SessionConfigValueId(valueID),
	); err != nil {
		return models.ACPModelOptions{}, err
	}

	options, err := s.Container.
		MakeACPMapper().
		ToDomain(s.client.ConfigOptions())
	if err != nil {
		return models.ACPModelOptions{}, fmt.Errorf("map ACP model options: %w", err)
	}

	return options, nil
}

func findConfigID(
	options []acp.SessionConfigOption,
	category acp.SessionConfigOptionCategory,
) (acp.SessionConfigId, error) {
	var configID acp.SessionConfigId
	found := false

	for _, option := range options {
		if option.Select == nil ||
			option.Select.Category == nil ||
			*option.Select.Category != category {
			continue
		}
		if found {
			return "", fmt.Errorf(
				"ACP session has multiple %q configuration options",
				category,
			)
		}

		configID = option.Select.Id
		found = true
	}

	if !found {
		return "", fmt.Errorf(
			"ACP session does not provide a %q configuration option",
			category,
		)
	}

	return configID, nil
}
