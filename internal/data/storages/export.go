package storages

import (
	"poc/internal/data/storages/conversation"
	"poc/internal/data/storages/graph"
	"poc/internal/data/storages/registry"
)

type SematicGraph = graph.DB
type Conversation = conversation.DB
type SemanticRegistry = registry.Storage
