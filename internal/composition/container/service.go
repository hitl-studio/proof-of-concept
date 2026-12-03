package container

import (
	"poc/internal/domain/usecases"
	"poc/internal/service/services"
	"poc/internal/service/usecases/project"
	"poc/internal/service/usecases/tree"
)

// Transient

func (c *Composition) MakeVirtualTreeService() services.VirtualTree {
	return services.VirtualTree{
		Container: c,
	}
}

func (c *Composition) MakeGetVirtualTreeUseCase() usecases.GetVirtualTree {
	return tree.UseCase{
		Container: c,
	}
}

func (c *Composition) MakeInitProjectUseCase() usecases.InitProject {
	return project.UseCase{
		Container: c,
	}
}
