package editor

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"

	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/calllog"
	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/document"
)

// TypstFormatter formats a complete Typst source using the typstyle executable.
type TypstFormatter struct{}

func (TypstFormatter) Format(doc *document.Document) (string, error) {
	calllog.Call("TypstFormatter.Format(doc *document.Document)")

	cmd := exec.Command("typstyle", "--no-reorder-import-items", "--wrap-text=none")
	cmd.Stdin = strings.NewReader(doc.Text())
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
