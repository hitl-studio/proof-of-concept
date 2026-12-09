package project

import (
	"strconv"
	"strings"

	"poc/internal/domain/models"
)

func (Formatter) FormatSearchResult(search models.SearchResult) string {
	var result strings.Builder
	if len(search.Matches) == 0 {
		result.WriteString("matches: empty")
	} else {
		result.WriteString("matches:")
		for _, match := range search.Matches {
			result.WriteString("\n  ")
			result.WriteString(match.Path)
			result.WriteByte(':')
			result.WriteString(strconv.Itoa(match.Line))
			result.WriteByte(':')
			result.WriteString(strconv.Itoa(match.Column))
			result.WriteString(": ")
			result.WriteString(match.Preview)
		}
	}

	if search.Truncated {
		result.WriteString("\ntruncated: true")
	}

	return result.String()
}
