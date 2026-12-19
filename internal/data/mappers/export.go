package mappers

import (
	"poc/internal/data/mappers/acp"
	"poc/internal/data/mappers/conversation"
	"poc/internal/data/mappers/graph"
	"poc/internal/data/mappers/registry"
	"poc/internal/data/mappers/settings"
)

type ACP = acp.Mapper
type SemanticGraph = graph.Mapper
type Conversation = conversation.Mapper
type SemanticRegistry = registry.Mapper
type Settings = settings.Mapper
