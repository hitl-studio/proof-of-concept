package project

import (
	"context"
	"fmt"
	"poc/internal/domain/models"
)

func (uc UseCase) Init(ctx context.Context) (models.Project, error) {
	// 0. Resolve the current project root.
	rootPath, err := uc.Container.MakeFileManager().CurrentDirectory()
	if err != nil {
		return models.Project{}, fmt.Errorf("get project root path: %w", err)
	}

	// 1. Restore the persisted conversation.
	conversation, err := uc.Container.MakeConversationRepository().GetConversation(ctx)
	if err != nil {
		return models.Project{}, fmt.Errorf("get project conversation: %w", err)
	}

	// 2. Load the local semantic registry.
	registry, err := uc.Container.MakeSemanticRegistryRepository().GetRegistry(ctx)
	if err != nil {
		return models.Project{}, fmt.Errorf("get project semantic registry: %w", err)
	}

	// 3. Load the semantic graph to determine the root of the virtual tree.
	semanticGraphRepository := uc.Container.MakeSemanticGraphRepository()
	semanticGraph, err := semanticGraphRepository.GetGraph(ctx)
	if err != nil {
		return models.Project{}, fmt.Errorf("get project semantic graph: %w", err)
	}

	// 4. Build the active virtual tree when the project has a semantic graph.
	virtualTree := models.VirtualTree{}
	if semanticGraph.RootID != "" {
		virtualTree, err = uc.Container.
			MakeGetVirtualTreeUseCase().
			GetForSubtree(ctx, semanticGraph.RootID)
		if err != nil {
			return models.Project{}, fmt.Errorf("get project virtual tree: %w", err)
		}

		// 5. Reload the graph because building the tree may update change errors.
		semanticGraph, err = semanticGraphRepository.GetGraph(ctx)
		if err != nil {
			return models.Project{}, fmt.Errorf("refresh project semantic graph: %w", err)
		}
	}

	// 6. Assemble the complete initial project state.
	return models.Project{
		RootPath:      rootPath,
		Conversation:  conversation,
		Registry:      registry,
		SemanticGraph: semanticGraph,
		VirtualTree:   virtualTree,
	}, nil
}
