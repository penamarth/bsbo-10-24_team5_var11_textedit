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

type Document struct {
	text, path, savedText string
	original              []byte
	bom                   bool
	newline               string
	files                 *FileSystemAPI
	diagnostics           []Diagnostic
}

func New(files *FileSystemAPI) *Document {
	return &Document{files: files, newline: "\n"}
}

func (d *Document) Text() string    { return d.text }
func (d *Document) Path() string    { return d.path }
func (d *Document) Newline() string { return d.newline }
func (d *Document) Modified() bool  { return d.text != d.savedText }

func (d *Document) SetText(text string) {
	d.text = text
	d.diagnostics = nil
}

func (d *Document) Open(path string) error {
	calllog.Call("Document.Open(path string)")
	return d.files.Read(d, path)
}
func (d *Document) Save(path string) error {
	calllog.Call("Document.Save(path string)")
	return d.files.Write(d, path)
}

// Snapshot captures the document for work outside the editor event loop.
func (d *Document) Snapshot() *Document {
	snapshot := *d
	// File operations replace original as a whole, so snapshots can share its bytes.
	snapshot.diagnostics = cloneDiagnostics(d.diagnostics)
	return &snapshot
}

// PlainText returns the text to check and its byte offsets in the source.
func (d *Document) PlainText() PlainText { return extractPlainText(d.text) }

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
		d.diagnostics[index].Skipped = true
	}
}
