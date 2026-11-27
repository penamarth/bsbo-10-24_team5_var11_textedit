package preview

import (
	"context"
	"strings"
	"testing"
)

func TestHtmlToTviewPageFormatsHeadingsAndText(t *testing.T) {
	raw := `<html><body><h1>Заголовок</h1><p>Обычный <strong>жирный</strong> текст.</p></body></html>`
	got := htmlToTviewPage(raw)
	if !strings.Contains(got, "Заголовок") || !strings.Contains(got, "[::b]жирный[::-]") {
		t.Fatalf("unexpected formatted output: %q", got)
	}
}

func TestTypstCLIAdapterMissingBinaryReturnsError(t *testing.T) {
	adapter := NewTypstCLIAdapter("nonexistent-typst-binary-12345")
	_, err := adapter.Compile(context.Background(), "= Hello")
	if err == nil {
		t.Fatal("expected system error when typst binary is missing")
	}
}
