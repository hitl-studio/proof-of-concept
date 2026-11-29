package container

import (
	domain_usecases "poc/internal/domain/usecases"
	service_usecases "poc/internal/service/usecases"
)

func (c *Composition) MakeInitProjectUseCase() domain_usecases.InitProject {
	return service_usecases.InitProject{}
}
