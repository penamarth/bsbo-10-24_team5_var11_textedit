package document

import (
	"fmt"
	"slices"
	"unicode/utf8"

	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/calllog"
)

type Diagnostic struct {
	Start, End    int
	Word, Message string
	Suggestions   []string
	Skipped       bool
}

// Document can be copied by value for asynchronous readers. Shared slices
// are replaced on write so each copy retains its own state.
type Document struct {
	text, path, savedText string
	original              []byte
	bom                   bool
	newline               string
	diagnostics           []Diagnostic
}

func New() *Document {
	return &Document{newline: "\n"}
}

func (d *Document) Text() string    { return d.text }
func (d *Document) Path() string    { return d.path }
func (d *Document) Newline() string { return d.newline }
func (d *Document) Modified() bool  { return d.text != d.savedText }

func (d *Document) SetText(text string) {
	d.text = text
	d.diagnostics = nil
}

func cloneDiagnostics(diagnostics []Diagnostic) []Diagnostic {
	out := slices.Clone(diagnostics)
	for i := range out {
		out[i].Suggestions = slices.Clone(out[i].Suggestions)
	}
	return out
}

func (d *Document) Diagnostics() []Diagnostic {
	return cloneDiagnostics(d.diagnostics)
}

func (d *Document) SetDiagnostics(diagnostics []Diagnostic) {
	d.diagnostics = cloneDiagnostics(diagnostics)
}

func (d *Document) SetSuggestions(index int, suggestions []string) {
	if index >= 0 && index < len(d.diagnostics) {
		d.diagnostics = slices.Clone(d.diagnostics)
		d.diagnostics[index].Suggestions = slices.Clone(suggestions)
	}
}

func (d *Document) ApplyFix(index int, replacement string) error {
	calllog.Call("Document.ApplyFix(index int, replacement string)")

	if index < 0 || index >= len(d.diagnostics) {
		return fmt.Errorf("ошибка устарела, повторите проверку")
	}
	e := d.diagnostics[index]
	if e.Start < 0 || e.End <= e.Start || e.End > len(d.text) ||
		!utf8.RuneStart(d.text[e.Start]) || (e.End < len(d.text) && !utf8.RuneStart(d.text[e.End])) {
		return fmt.Errorf("ошибка устарела, повторите проверку")
	}
	d.SetText(d.text[:e.Start] + replacement + d.text[e.End:])
	return nil
}

func (d *Document) SkipError(index int) {
	if index >= 0 && index < len(d.diagnostics) {
		d.diagnostics = slices.Clone(d.diagnostics)
		d.diagnostics[index].Skipped = true
	}
}
