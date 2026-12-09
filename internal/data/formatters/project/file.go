package project

import (
	"strings"

	"poc/internal/domain/models"
)

func (Formatter) FormatTextFile(file models.TextFile) string {
	var result strings.Builder
	result.WriteString("path: ")
	result.WriteString(file.Path)
	result.WriteString("\ncontent:")

	if file.Content != "" {
		result.WriteByte('\n')
		result.WriteString(file.Content)
	}

	return result.String()
}
