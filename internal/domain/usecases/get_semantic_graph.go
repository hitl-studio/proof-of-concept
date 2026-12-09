package usecases

import "poc/internal/domain/models"

// GetSemanticGraphUseCase provides subsequent project semantic graph states.
type GetSemanticGraphUseCase interface {
	// Get returns the stream of semantic graph states produced after mutations.
	Get() <-chan models.SemanticGraph
}
