package container

import (
	"poc/internal/domain/usecases"
	"poc/internal/service/services"
	"poc/internal/service/usecases/conversation"
	"poc/internal/service/usecases/graph"
	"poc/internal/service/usecases/project"
	"poc/internal/service/usecases/tree"
)

// Scope

func (c *Composition) MakeConversationService() *services.Conversation {
	if c.conversationService != nil {
		return c.conversationService
	}

	c.conversationService = &services.Conversation{
		Container: c,
	}

	return c.conversationService
}

// Transient

func (c *Composition) MakeVirtualTreeService() services.VirtualTree {
	return services.VirtualTree{
		Container: c,
	}
}

func (c *Composition) MakeSemanticGraphService() services.SemanticGraph {
	return services.SemanticGraph{
		Container: c,
	}
}

func (c *Composition) MakeChangeSemanticNodeStateUseCase() usecases.ChangeSemanticNodeState {
	return graph.UseCase{
		Container: c,
	}
}

func (c *Composition) MakeSendMessageUseCase() usecases.SendMessage {
	return conversation.UseCase{
		Container: c,
	}
}

func (c *Composition) MakeGetConversationUseCase() usecases.GetConversation {
	return conversation.UseCase{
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
