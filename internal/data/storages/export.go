package storages

import (
	"poc/internal/data/storages/conversation"
	"poc/internal/data/storages/graph"
	"poc/internal/data/storages/registry"
	"poc/internal/data/storages/settings"
)

type SematicGraph = graph.DB
type Conversation = conversation.DB
type SemanticRegistry = registry.Storage
type Settings = settings.Storage
