package services

import (
	"context"

	"poc/internal/service/services/acp"
	"poc/internal/service/services/conversation"
	"poc/internal/service/services/graph"
	"poc/internal/service/services/project"
	"poc/internal/service/services/tree"
)

type VirtualTree = tree.Service
type SemanticGraph = graph.Service
type Conversation = conversation.Service
type Project = project.Service
type ProjectConfig = project.Config
type ACP = acp.Service

func NewSemanticGraph(
	ctx context.Context,
	container graph.Container,
) *graph.Service {
	return graph.New(ctx, container)
}

func NewProject(
	container project.Container,
	config project.Config,
	root string,
) (project.Service, error) {
	return project.New(container, config, root)
}
