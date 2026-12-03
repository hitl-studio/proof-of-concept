package repositories

import (
	"poc/internal/data/repositories/conversation"
	"poc/internal/data/repositories/graph"
	"poc/internal/data/repositories/registry"
)

type SemanticGraph = graph.Repository
type SemanticRegistry = registry.Repository
type Conversation = conversation.Repository
