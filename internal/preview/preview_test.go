package preview

import (
	"context"
	"os/exec"
	"strings"
	"testing"

	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/document"
)

func documentWithText(text string) *document.Document {
	doc := document.New(nil)
	doc.SetText(text)
	return doc
}

func TestTypstCLIAdapterRendersDocument(t *testing.T) {
	path, err := exec.LookPath("typst")
	if err != nil {
		t.Skip("typst not in PATH")
	}
	result, err := NewTypstCLIAdapter(path).Compile(context.Background(), documentWithText("= Проверка\n\n#(2 + 3)"))
	if err != nil || !result.Success {
		t.Fatalf("preview failed: %+v, %v", result, err)
	}
	if !strings.Contains(result.Content, "Проверка") || !strings.Contains(result.Content, "\n5\n") {
		t.Fatalf("preview missing heading or calculation: %q", result.Content)
	}
}

func TestHtmlToTviewPageFormatsHeadingsAndText(t *testing.T) {
	raw := `<html><body><h1>Заголовок</h1><p>Обычный <strong>жирный</strong> текст.</p></body></html>`
	got := htmlToTviewPage(raw)
	if !strings.Contains(got, "Заголовок") || !strings.Contains(got, "[::b]жирный[::-]") {
		t.Fatalf("unexpected formatted output: %q", got)
	}
}

func TestTypstCLIAdapterMissingBinaryReturnsError(t *testing.T) {
	adapter := NewTypstCLIAdapter("nonexistent-typst-binary-12345")
	_, err := adapter.Compile(context.Background(), documentWithText("= Hello"))
	if err == nil {
		t.Fatal("expected system error when typst binary is missing")
	}
}
