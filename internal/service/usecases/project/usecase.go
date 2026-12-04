package project

import (
	"poc/internal/core/fs"
	"poc/internal/domain/repositories"
	"poc/internal/domain/usecases"
)

type Container interface {
	MakeFileManager() *fs.Manager
	MakeSemanticRegistryRepository() repositories.SemanticRegistry
	MakeSemanticGraphRepository() repositories.SemanticGraph
	MakeGetConversationUseCase() usecases.GetConversation
	MakeGetVirtualTreeUseCase() usecases.GetVirtualTree
}

type UseCase struct {
	Container Container
}
