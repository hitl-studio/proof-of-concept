package graph

import (
	"strings"
)

type writer struct {
	strings.Builder
}

func (w *writer) line(indent int, value string) {
	if w.Len() > 0 {
		w.WriteByte('\n')
	}
	w.WriteString(strings.Repeat("  ", indent))
	w.WriteString(value)
}

func (w *writer) block(indent int, key string, value string) {
	if value == "" {
		w.line(indent, key+`: ""`)
		return
	}

	w.line(indent, key+": |")
	for line := range strings.SplitSeq(value, "\n") {
		w.line(indent+1, line)
	}
}
