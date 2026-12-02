package container

import (
	"poc/internal/data/coders/semantic"
	"poc/internal/data/repositories/conversation"
	"poc/internal/data/repositories/graph"
	"poc/internal/domain/repositories"
)

// Transient

func (c *Composition) MakeSemanticGraphRepository() repositories.SemanticGraph {
	return graph.Repository{
		Container: c,
	}
}

func (c *Composition) MakeConversationRepository() repositories.Conversation {
	return conversation.Repository{
		Container: c,
	}
}

func (c *Composition) MakeSemanticGraphCoder() semantic.Coder {
	return semantic.Coder{}
}
