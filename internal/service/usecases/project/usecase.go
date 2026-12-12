package project

import (
	"poc/internal/core/fs"
	"poc/internal/domain/repositories"
	"poc/internal/domain/usecases"
	"poc/internal/service/services"
)

type Container interface {
	MakeFileManager() *fs.Manager
	MakeProjectService() (*services.Project, error)
	MakeSemanticRegistryRepository() repositories.SemanticRegistry
	MakeSemanticGraphService() *services.SemanticGraph
	MakeGetConversationUseCase() usecases.GetConversation
	MakeGetVirtualTreeUseCase() usecases.GetVirtualTree
}

type UseCase struct {
	Container Container
}
