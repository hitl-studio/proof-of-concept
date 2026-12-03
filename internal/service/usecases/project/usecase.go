package project

import (
	"poc/internal/core/fs"
	"poc/internal/domain/repositories"
	"poc/internal/domain/usecases"
)

type Container interface {
	MakeFileManager() *fs.Manager
	MakeConversationRepository() repositories.Conversation
	MakeSemanticRegistryRepository() repositories.SemanticRegistry
	MakeSemanticGraphRepository() repositories.SemanticGraph
	MakeGetVirtualTreeUseCase() usecases.GetVirtualTree
}

type UseCase struct {
	Container Container
}
