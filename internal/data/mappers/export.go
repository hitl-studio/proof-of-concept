package mappers

import (
	"poc/internal/data/mappers/conversation"
	"poc/internal/data/mappers/graph"
	"poc/internal/data/mappers/registry"
)

type SemanticGraph = graph.Mapper
type Conversation = conversation.Mapper
type SemanticRegistry = registry.Mapper
