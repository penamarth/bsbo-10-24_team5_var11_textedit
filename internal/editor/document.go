package editor

import (
	"bytes"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"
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

func NewDocument(files *FileSystemAPI) *Document {
	return &Document{files: files, newline: "\n"}
}

func (d *Document) Text() string   { return d.text }
func (d *Document) Path() string   { return d.path }
func (d *Document) Modified() bool { return d.text != d.savedText }

func (d *Document) SetText(text string) {
	d.text = text
	d.diagnostics = nil
}

// Format uses the complete current source, including unsaved changes.
func (d *Document) Format(formatter Formatter) (string, error) {
	return formatter.Format(d.text)
}

func (d *Document) Open(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	data, err := d.files.Read(abs)
	if err != nil {
		return err
	}
	if !utf8.Valid(data) {
		return fmt.Errorf("файл %q не содержит корректный UTF-8", path)
	}
	bom := bytes.HasPrefix(data, []byte{0xef, 0xbb, 0xbf})
	content := data
	if bom {
		content = content[3:]
	}
	newline := "\n"
	if bytes.Contains(content, []byte("\r\n")) {
		newline = "\r\n"
	}
	text := strings.ReplaceAll(string(content), "\r\n", "\n")
	d.text, d.savedText, d.path = text, text, abs
	d.bom, d.newline, d.original = bom, newline, bytes.Clone(data)
	d.diagnostics = nil
	return nil
}

func (d *Document) Save(path string) error {
	if path == "" {
		return fmt.Errorf("не указан путь сохранения")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	data := []byte(strings.ReplaceAll(d.text, "\n", d.newline))
	if d.bom {
		data = append([]byte{0xef, 0xbb, 0xbf}, data...)
	}
	if !d.Modified() && d.original != nil {
		data = bytes.Clone(d.original)
	}
	if err := d.files.Write(abs, data); err != nil {
		return err
	}
	d.path, d.savedText, d.original = abs, d.text, data
	return nil
}

// PlainText returns the text to check and its byte offsets in the source.
func (d *Document) PlainText() plainText { return extractPlainText(d.text) }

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
