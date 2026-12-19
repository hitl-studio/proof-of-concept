package usecases

import (
	"context"

	"poc/internal/domain/models"
)

// ManageACP configures and removes the ACP agent used by the application.
type ManageACP interface {
	// Configure parses an ACP launch command, verifies that the agent can be
	// initialized, persists the resulting configuration, and returns it.
	Configure(
		ctx context.Context,
		command string,
	) (models.ACPConfiguration, error)

	// Connect starts an ACP client from the persisted configuration when no
	// client is active. Calling Connect for an active client has no effect.
	Connect(ctx context.Context) error

	// ModelOptions returns the model and reasoning options exposed by the
	// active ACP session.
	ModelOptions() (models.ACPModelOptions, error)

	// SelectModel selects a model in the active ACP session, persists the
	// resulting model configuration, and returns the updated options.
	SelectModel(
		ctx context.Context,
		modelID string,
	) (models.ACPModelOptions, error)

	// SelectReasoning selects a reasoning level in the active ACP session,
	// persists the resulting model configuration, and returns the updated
	// options.
	SelectReasoning(
		ctx context.Context,
		reasoningID string,
	) (models.ACPModelOptions, error)

	// Remove stops the active ACP client and removes its persisted
	// configuration.
	Remove(ctx context.Context) error
}
