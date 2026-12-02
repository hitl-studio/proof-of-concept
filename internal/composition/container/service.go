package container

import (
	"poc/internal/domain/usecases"
	"poc/internal/service/usecases/project"
)

func (c *Composition) MakeInitProjectUseCase() usecases.InitProject {
	return project.UseCase{}
}
