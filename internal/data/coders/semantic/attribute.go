package semantic

import (
	"fmt"
	"sort"

	"github.com/google/uuid"

	"poc/internal/data/entities"
	"poc/internal/domain/models"
)

func newAttribute(
	nodeID string,
	key models.SemanticAttributeKeyType,
	value string,
	position int,
) entities.Attribute {
	return entities.Attribute{
		ID:       uuid.NewString(),
		NodeID:   nodeID,
		Key:      string(key),
		Value:    value,
		Position: position,
	}
}

func sortedAttributes(
	attributes []entities.Attribute,
	key models.SemanticAttributeKeyType,
) []entities.Attribute {
	filtered := make([]entities.Attribute, 0, len(attributes))
	for _, attribute := range attributes {
		if attribute.Key == string(key) {
			filtered = append(filtered, attribute)
		}
	}
	sort.SliceStable(filtered, func(i, j int) bool {
		return filtered[i].Position < filtered[j].Position
	})
	return filtered
}

func requiredAttribute(
	attributes []entities.Attribute,
	key models.SemanticAttributeKeyType,
) (string, error) {
	for _, attribute := range attributes {
		if attribute.Key == string(key) {
			return attribute.Value, nil
		}
	}
	return "", fmt.Errorf("required attribute %q not found", key)
}

func optionalAttribute(
	attributes []entities.Attribute,
	key models.SemanticAttributeKeyType,
) string {
	for _, attribute := range attributes {
		if attribute.Key == string(key) {
			return attribute.Value
		}
	}
	return ""
}
