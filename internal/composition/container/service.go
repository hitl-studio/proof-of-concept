package container

import (
	"fmt"

	"poc/internal/domain/usecases"
	"poc/internal/service/services"

	acpusecase "poc/internal/service/usecases/acp"
	"poc/internal/service/usecases/conversation"
	"poc/internal/service/usecases/graph"
	"poc/internal/service/usecases/project"
	"poc/internal/service/usecases/tree"
)

const (
	projectMaxTextFileSize      = 4 << 20
	projectDefaultSearchResults = 100
	projectMaximumSearchResults = 500
	versionControlDirectoryName = ".git"
)

// Scope

func (c *Composition) MakeACPService() *services.ACP {
	if c.acpService != nil {
		return c.acpService
	}

	c.acpService = &services.ACP{
		Container: c,
	}

	return c.acpService
}

func (c *Composition) MakeConversationService() *services.Conversation {
	if c.conversationService != nil {
		return c.conversationService
	}

	c.conversationService = &services.Conversation{
		Container: c,
	}

	return c.conversationService
}

func (c *Composition) MakeSemanticGraphService() *services.SemanticGraph {
	if c.semanticGraphService != nil {
		return c.semanticGraphService
	}

	c.semanticGraphService = services.NewSemanticGraph(c.appContext, c)

	return c.semanticGraphService
}

func (c *Composition) MakeProjectService() (*services.Project, error) {
	if c.projectService != nil {
		return c.projectService, nil
	}

	root, err := c.MakeFileManager().CurrentDirectory()
	if err != nil {
		return nil, fmt.Errorf("get project root: %w", err)
	}

	config := services.ProjectConfig{
		ProjectStateDirectory: stateDirectoryName,
		VersionControlFolder:  versionControlDirectoryName,
	}
	service, err := services.NewProject(c, config, root)
	if err != nil {
		return nil, fmt.Errorf("make project service: %w", err)
	}

	c.projectService = &service
	return c.projectService, nil
}

// Transient

func (c *Composition) MakeVirtualTreeService() services.VirtualTree {
	return services.VirtualTree{
		Container: c,
	}
}

func (c *Composition) MakeManageACPUseCase() usecases.ManageACP {
	return acpusecase.UseCase{
		Container: c,
	}
}

func (c *Composition) MakeChangeSemanticNodeStateUseCase() usecases.ChangeSemanticNodeState {
	return graph.UseCase{
		Container: c,
	}
}

func (c *Composition) MakeGetSemanticGraphUseCase() usecases.GetSemanticGraph {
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

func (c *Composition) MakeMaterializeChangesUseCase() usecases.MaterializeChanges {
	return project.UseCase{
		Container: c,
	}
}

func (c *Composition) MakeInitProjectUseCase() usecases.InitProject {
	return project.UseCase{
		Container: c,
	}
}
