package editor

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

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

// TypstFormatter formats a complete Typst source using the typstyle executable.
type TypstFormatter struct{}

func (TypstFormatter) Format(text string) (string, error) {
	cmd := exec.Command("typstyle", "--no-reorder-import-items", "--wrap-text=none")
	cmd.Stdin = strings.NewReader(text)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	reason := typstyleReason(stderr.String())
	if err != nil {
		if reason != "" {
			return "", fmt.Errorf("Typstyle: %s: %w", reason, err)
		}
		return "", fmt.Errorf("Typstyle: %w", err)
	}
	if reason != "" {
		return "", fmt.Errorf("Typstyle: %s", reason)
	}
	return string(out), nil
}

// Keep external diagnostics short enough for the editor's modal dialog.
func typstyleReason(stderr string) string {
	const maxRunes = 160
	message := []rune(strings.Join(strings.Fields(stderr), " "))
	if len(message) > maxRunes {
		return string(message[:maxRunes-1]) + "…"
	}
	return string(message)
}
