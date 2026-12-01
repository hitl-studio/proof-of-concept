package semantic

import (
	"sort"

	"poc/internal/data/entities"
	"poc/internal/domain/models"

	"github.com/google/uuid"
)

func newRelation(
	originID string,
	destinationID string,
	kind models.SemanticRelationKindType,
	position int,
) entities.Relation {
	return entities.Relation{
		ID:            uuid.NewString(),
		Kind:          string(kind),
		OriginID:      originID,
		DestinationID: destinationID,
		Position:      position,
	}
}

func sortedRelations(
	relations []entities.Relation,
	kind models.SemanticRelationKindType,
) []entities.Relation {
	filtered := make([]entities.Relation, 0, len(relations))
	for _, relation := range relations {
		if relation.Kind == string(kind) {
			filtered = append(filtered, relation)
		}
	}
	sort.SliceStable(filtered, func(i, j int) bool {
		return filtered[i].Position < filtered[j].Position
	})
	return filtered
}
