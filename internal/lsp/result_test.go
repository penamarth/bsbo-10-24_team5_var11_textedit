package lsp

import (
	"encoding/json"
	"testing"

	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/document"
)

func documentWithText(text string) *document.Document {
	doc := document.New(nil)
	doc.SetText(text)
	return doc
}

func TestLSPPositions(t *testing.T) {
	text := "и😀\r\n\rX\n"
	starts := lineStarts(text)
	for off, p := range map[int]Position{0: {0, 0}, 2: {0, 1}, 6: {0, 3}, 8: {1, 0}, 9: {2, 0}, 10: {2, 1}, 11: {3, 0}} {
		got, ok := p.offset(text, starts)
		if !ok || got != off || positionAt(text, off) != p {
			t.Fatalf("offset %d, position %v -> %d", off, p, got)
		}
	}
	for _, p := range []Position{{-1, 0}, {3, 1}, {0, 2}, {4, 0}} {
		if _, ok := p.offset(text, starts); ok {
			t.Fatalf("accepted %v", p)
		}
	}
}

func TestCompletionEdits(t *testing.T) {
	source := "😀\r\n#fu"
	raw := json.RawMessage(`[{"label":"func","textEdit":{"newText":"func(${1:arg})$0","range":{"start":{"line":1,"character":1},"end":{"line":1,"character":3}}},"insertTextFormat":2,"additionalTextEdits":[{"newText":"// import\n","range":{"start":{"line":0,"character":0},"end":{"line":0,"character":0}}}]},{"label":"bad","textEdit":{"newText":"x","range":{"start":{"line":0,"character":1},"end":{"line":1,"character":3}}}}]`)
	items, err := completions(raw, source, len(source))
	if err != nil || len(items) != 1 {
		t.Fatalf("items = %+v, %v", items, err)
	}
	start, end, text, cursor := items[0].Replacement(documentWithText(source))
	if got := source[:start] + text + source[end:]; got != "// import\n😀\r\n#func(arg)" || cursor != len("// import\n😀\r\n#func(") {
		t.Fatalf("replacement %q, cursor %d", got, cursor)
	}
}

func TestCompletionFallback(t *testing.T) {
	for _, response := range []string{`{"items":[{"label":"name"}]}`, `[{"label":"n","insertText":"name"}]`} {
		items, err := completions(json.RawMessage(response), "#na", 3)
		if err != nil || len(items) != 1 {
			t.Fatalf("items %v, %v", items, err)
		}
		start, end, text, _ := items[0].Replacement(documentWithText("#na"))
		if start != 1 || end != 3 || text != "name" {
			t.Fatal(start, end, text)
		}
	}
}

func TestHoverContents(t *testing.T) {
	for raw, want := range map[string]string{`null`: "", `{"kind":"markdown","value":"a"}`: "a", `["a",{"language":"typst","value":"b"}]`: "a\n\nb"} {
		if got := hoverText(json.RawMessage(raw)); got != want {
			t.Fatalf("%s -> %q", raw, got)
		}
	}
}
