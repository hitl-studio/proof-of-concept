package graph

import "poc/internal/domain/models"

func (uc UseCase) Get() <-chan models.SemanticGraph {
	return uc.Container.MakeSemanticGraphService().Output()
}
