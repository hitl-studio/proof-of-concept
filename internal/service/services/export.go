package services

import (
	"poc/internal/service/services/conversation"
	"poc/internal/service/services/graph"
	"poc/internal/service/services/tree"
)

type VirtualTree = tree.Service
type SemanticGraph = graph.Service
type Conversation = conversation.Service
