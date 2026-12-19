package repositories

import (
	"context"

	"poc/internal/domain/models"
)

// Settings provides persistent access to independent application
// configuration models.
type Settings interface {
	// GetACPConfiguration returns the command used to start an ACP agent. It
	// returns an empty configuration when none is stored.
	GetACPConfiguration(ctx context.Context) (models.ACPConfiguration, error)

	// SaveACPConfiguration persists the command used to start an ACP agent.
	SaveACPConfiguration(
		ctx context.Context,
		configuration models.ACPConfiguration,
	) error

	// DeleteACPConfiguration removes the persisted ACP agent command.
	DeleteACPConfiguration(ctx context.Context) error

	// GetACPModelConfiguration returns the selected ACP model and reasoning
	// level. It returns an empty configuration when the agent's current values
	// should be used.
	GetACPModelConfiguration(
		ctx context.Context,
	) (models.ACPModelConfiguration, error)

	// SaveACPModelConfiguration persists the selected ACP model and reasoning
	// level.
	SaveACPModelConfiguration(
		ctx context.Context,
		configuration models.ACPModelConfiguration,
	) error

	// DeleteACPModelConfiguration removes the selected ACP model and reasoning
	// level so that the agent's current values are used.
	DeleteACPModelConfiguration(ctx context.Context) error

	// GetThemeConfiguration returns the selected application theme. It returns
	// an empty configuration when the default theme should be used.
	GetThemeConfiguration(ctx context.Context) (models.ThemeConfiguration, error)

	// SaveThemeConfiguration persists the selected application theme.
	SaveThemeConfiguration(
		ctx context.Context,
		configuration models.ThemeConfiguration,
	) error

	// DeleteThemeConfiguration removes the selected application theme so that
	// the default theme is used.
	DeleteThemeConfiguration(ctx context.Context) error
}
