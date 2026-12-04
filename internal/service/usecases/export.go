package usecases

import (
	"poc/internal/service/usecases/conversation"
	"poc/internal/service/usecases/graph"
	"poc/internal/service/usecases/project"
	"poc/internal/service/usecases/tree"
)

type Project = project.UseCase
type Tree = tree.UseCase
type Conversation = conversation.UseCase
type Graph = graph.UseCase
