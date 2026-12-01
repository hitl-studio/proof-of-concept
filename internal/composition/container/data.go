package container

import (
	"poc/internal/data/coders/semantic"
	data_repositories "poc/internal/data/repositories"
	domain_repositories "poc/internal/domain/repositories"
)

// Transient

func (c *Composition) MakeSemanticGraphRepository() domain_repositories.SemanticGraph {
	return data_repositories.SemanticGraph{
		Container: c,
	}
}

func (c *Composition) MakeConversationRepository() domain_repositories.Conversation {
	return data_repositories.Conversation{
		Container: c,
	}
}

func (c *Composition) MakeSemanticGraphCoder() semantic.Coder {
	return semantic.Coder{}
}
