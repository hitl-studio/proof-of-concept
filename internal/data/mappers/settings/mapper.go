package settings

import (
	"fmt"
	"strings"
	"unicode"

	"poc/internal/domain/models"
)

type Mapper struct{}

func (Mapper) ToDomain(command string) (models.ACPConfiguration, error) {
	parts, err := splitCommand(command)
	if err != nil {
		return models.ACPConfiguration{}, fmt.Errorf("parse ACP command: %w", err)
	}
	if len(parts) == 0 || parts[0] == "" {
		return models.ACPConfiguration{}, fmt.Errorf("parse ACP command: executable is empty")
	}

	return models.ACPConfiguration{
		Executable: parts[0],
		Arguments:  parts[1:],
	}, nil
}

func splitCommand(command string) ([]string, error) {
	parts := make([]string, 0)
	var part strings.Builder

	var quote rune
	escaped := false
	started := false

	for _, character := range command {
		if escaped {
			part.WriteRune(character)
			escaped = false
			started = true
			continue
		}

		switch quote {
		case '\'':
			if character == '\'' {
				quote = 0
			} else {
				part.WriteRune(character)
			}
		case '"':
			switch character {
			case '"':
				quote = 0
			case '\\':
				escaped = true
			default:
				part.WriteRune(character)
			}
		default:
			switch {
			case unicode.IsSpace(character):
				if started {
					parts = append(parts, part.String())
					part.Reset()
					started = false
				}
			case character == '\'' || character == '"':
				quote = character
				started = true
			case character == '\\':
				escaped = true
				started = true
			default:
				part.WriteRune(character)
				started = true
			}
		}
	}

	if escaped {
		return nil, fmt.Errorf("unfinished escape sequence")
	}
	if quote != 0 {
		return nil, fmt.Errorf("unterminated %q quote", quote)
	}
	if started {
		parts = append(parts, part.String())
	}

	return parts, nil
}
