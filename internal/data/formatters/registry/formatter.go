package registry

import (
	"slices"
	"sort"
	"strings"

	"poc/internal/domain/models"
)

type Formatter struct{}

func (Formatter) Format(registry models.SemanticRegistry) string {
	if len(registry.Context) == 0 {
		return "semantic registry: empty"
	}

	contexts := slices.Clone(registry.Context)
	sort.SliceStable(contexts, func(i int, j int) bool {
		return contexts[i].Path < contexts[j].Path
	})

	var result strings.Builder
	result.WriteString("semantic registry:")
	for _, context := range contexts {
		result.WriteString("\n  ")
		result.WriteString(context.Path)
		result.WriteString(": ")
		result.WriteString(strings.ReplaceAll(context.Description, "\n", "\n    "))
	}

	return result.String()
}
