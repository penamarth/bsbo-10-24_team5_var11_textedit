package editor

import "strings"

// Formatter transforms a document's source without changing the document.
type Formatter interface {
	Format(text string) (string, error)
}

// TextFormatter removes spaces and tabs at the end of each line.
type TextFormatter struct{}

func (TextFormatter) Format(text string) (string, error) {
	var formatted strings.Builder
	formatted.Grow(len(text))
	start := 0
	for i := 0; i < len(text); i++ {
		if text[i] == '\n' || text[i] == '\r' {
			formatted.WriteString(strings.TrimRight(text[start:i], " \t"))
			formatted.WriteByte(text[i])
			start = i + 1
		}
	}
	formatted.WriteString(strings.TrimRight(text[start:], " \t"))
	return formatted.String(), nil
}
