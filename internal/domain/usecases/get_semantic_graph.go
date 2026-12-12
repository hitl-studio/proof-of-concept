package usecases

import "poc/internal/domain/models"

// GetSemanticGraph provides subsequent project semantic graph states.
type GetSemanticGraph interface {
	// Get returns the stream of semantic graph states produced after mutations.
	Get() <-chan models.SemanticGraph
}
