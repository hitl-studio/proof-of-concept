package project

import (
	"strconv"
	"strings"

	"poc/internal/domain/models"
)

func (Formatter) FormatDirectory(directory models.Directory) string {
	var result strings.Builder
	result.WriteString("path: ")
	result.WriteString(directory.Path)

	if len(directory.Entries) == 0 {
		result.WriteString("\nentries: empty")
		return result.String()
	}

	result.WriteString("\nentries:")
	for _, entry := range directory.Entries {
		result.WriteString("\n  ")
		result.WriteString(string(entry.Kind))
		result.WriteByte(' ')
		result.WriteString(entry.Path)

		if entry.Kind == models.FileKindFile {
			result.WriteByte(' ')
			result.WriteString(strconv.FormatInt(entry.Size, 10))
			result.WriteString(" bytes")
		}
	}

	return result.String()
}
