package editor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"

	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/document"
)

type formatterFunc func(*document.Document) (string, error)

func (f formatterFunc) Format(doc *document.Document) (string, error) { return f(doc) }

func TestTerminalFormatPassesCurrentDocumentToStrategy(t *testing.T) {
	path := filepath.Join(t.TempDir(), "document.TYP")
	if err := os.WriteFile(path, []byte("saved"), 0600); err != nil {
		t.Fatal(err)
	}
	a, r, key := terminal(t)
	a.OpenInitial(path)
	r.area.Select(len("saved"), len("saved"))
	typeText(key, " edit")
	calls := 0
	a.formatters[".typ"] = formatterFunc(func(doc *document.Document) (string, error) {
		calls++
		if doc != a.document {
			t.Fatal("formatter did not receive the active document")
		}
		if doc.Path() != path || doc.Text() != "saved edit" || !doc.Modified() {
			t.Fatalf("formatter received path %q, text %q, modified = %v", doc.Path(), doc.Text(), doc.Modified())
		}
		return "formatted", nil
	})

	key(tcell.KeyCtrlG, 0)

	if calls != 1 || a.document.Text() != "formatted" {
		t.Fatalf("format: %d calls, document = %q", calls, a.document.Text())
	}
}

func TestTerminalFormatWholeDocumentAndUndo(t *testing.T) {
	path := filepath.Join(t.TempDir(), "document.txt")
	original := "first \t\r\n   second  \r\nlast"
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	a, r, key := terminal(t)
	a.OpenInitial(path)
	r.area.Select(len(a.document.Text()), len(a.document.Text()))
	typeText(key, " edit  ")
	key(tcell.KeyTab, 0)
	before := "first \t\r\n   second  \r\nlast edit  \t"
	if a.document.Text() != before {
		t.Fatalf("input: got %q, want %q", a.document.Text(), before)
	}
	r.area.Select(0, len("first"))
	key(tcell.KeyCtrlG, 0)
	want := "first\r\n   second\r\nlast edit"
	if r.area.GetText() != want || a.document.Text() != want || !a.document.Modified() ||
		!strings.Contains(r.status.GetText(false), "несохранённые") {
		t.Fatalf("format: area=%q document=%q modified=%v", r.area.GetText(), a.document.Text(), a.document.Modified())
	}
	if disk, err := os.ReadFile(path); err != nil || string(disk) != original {
		t.Fatalf("format changed the file: %q, %v", disk, err)
	}
	key(tcell.KeyCtrlG, 0)
	key(tcell.KeyCtrlZ, 0)
	if r.area.GetText() != before || a.document.Text() != before || !a.document.Modified() {
		t.Fatalf("undo: area=%q document=%q modified=%v", r.area.GetText(), a.document.Text(), a.document.Modified())
	}
	key(tcell.KeyCtrlY, 0)
	if a.document.Text() != want {
		t.Fatalf("redo: got %q, want %q", a.document.Text(), want)
	}
	key(tcell.KeyF2, 0)
	if disk, err := os.ReadFile(path); err != nil || string(disk) != "first\r\n   second\r\nlast edit" {
		t.Fatalf("save: %q, %v", disk, err)
	}
	if a.document.Modified() {
		t.Fatal("saved document is still marked modified")
	}
	if !strings.Contains(r.status.GetText(false), "Сохранён") {
		t.Fatal("saved status was not displayed")
	}
}

func TestTerminalFormatNewDocumentRestoresModifiedState(t *testing.T) {
	a, r, key := terminal(t)
	typeText(key, "  ")
	key(tcell.KeyCtrlG, 0)
	if r.area.GetText() != "" || a.document.Modified() {
		t.Fatal("format should return the new document to its saved state")
	}
	key(tcell.KeyCtrlZ, 0)
	if r.area.GetText() != "  " || !a.document.Modified() {
		t.Fatal("undo should restore the unsaved text and modified state")
	}
}

func TestTerminalFormatNoChangePreservesRedo(t *testing.T) {
	a, _, key := terminal(t)
	key(tcell.KeyRune, 'x')
	key(tcell.KeyCtrlZ, 0)
	key(tcell.KeyCtrlG, 0)
	key(tcell.KeyCtrlY, 0)
	if a.document.Text() != "x" {
		t.Fatal("formatting an unchanged document destroyed redo history")
	}
}

func TestTerminalFormatIsSeparateFromFollowingTyping(t *testing.T) {
	a, _, key := terminal(t)
	typeText(key, "x  ")
	key(tcell.KeyCtrlG, 0)
	key(tcell.KeyRune, '!')
	key(tcell.KeyCtrlZ, 0)
	if a.document.Text() != "x" {
		t.Fatalf("undo typing: %q", a.document.Text())
	}
	key(tcell.KeyCtrlZ, 0)
	if a.document.Text() != "x  " {
		t.Fatalf("undo formatting: %q", a.document.Text())
	}
}

func TestTerminalFormatUnsupportedDocument(t *testing.T) {
	path := filepath.Join(t.TempDir(), "document.md")
	if err := os.WriteFile(path, []byte("source  "), 0600); err != nil {
		t.Fatal(err)
	}
	a, r, key := terminal(t)
	a.OpenInitial(path)
	r.area.Select(len(a.document.Text()), len(a.document.Text()))
	key(tcell.KeyRune, '!')
	key(tcell.KeyCtrlG, 0)
	if !a.dialog || a.document.Text() != "source  !" || !a.document.Modified() {
		t.Fatal("unsupported format did not leave the buffer intact and show a message")
	}
	key(tcell.KeyEscape, 0)
	key(tcell.KeyCtrlZ, 0)
	if a.document.Text() != "source  " || a.document.Modified() {
		t.Fatal("unsupported format changed the undo history")
	}
}

func TestTerminalFormatBlockedByDialog(t *testing.T) {
	a, r, key := terminal(t)
	typeText(key, "text  ")
	key(tcell.KeyF3, 0)
	_, dialog := r.pages.GetFrontPage()
	focus := r.app.GetFocus()
	key(tcell.KeyCtrlG, 0)
	_, current := r.pages.GetFrontPage()
	if !a.dialog || current != dialog || r.app.GetFocus() != focus || a.document.Text() != "text  " {
		t.Fatal("format command interfered with the active dialog")
	}
	key(tcell.KeyEscape, 0)
	key(tcell.KeyCtrlG, 0)
	if a.document.Text() != "text" {
		t.Fatal("format command did not work after closing the dialog")
	}
}

func TestTerminalFormatPreservesMixedLineEndingsOnSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mixed.txt")
	if err := os.WriteFile(path, []byte("a  \r\nb  \nc  "), 0600); err != nil {
		t.Fatal(err)
	}
	a, _, key := terminal(t)
	a.OpenInitial(path)
	key(tcell.KeyCtrlG, 0)
	key(tcell.KeyF2, 0)
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if want := "a\r\nb\nc"; string(got) != want {
		t.Fatalf("saved line endings: got %q, want %q", got, want)
	}
}

func TestTerminalFormatPreservesPastedLineEndingsAndUndo(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mixed.txt")
	original := "\ufeffa  \r\nb  "
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	a, r, key := terminal(t)
	a.OpenInitial(path)
	r.area.Select(len(a.document.Text()), len(a.document.Text()))
	r.area.SetClipboard(nil, func() string { return "\nc\t" })
	key(tcell.KeyCtrlV, 0)
	before := "a  \r\nb  \nc\t"
	if got := a.document.Text(); got != before {
		t.Fatalf("paste: got %q, want %q", got, before)
	}
	key(tcell.KeyCtrlG, 0)
	want := "a\r\nb\nc"
	if got := a.document.Text(); got != want {
		t.Fatalf("format: got %q, want %q", got, want)
	}
	if disk, err := os.ReadFile(path); err != nil || string(disk) != original {
		t.Fatalf("format changed the file: %q, %v", disk, err)
	}
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != before || !a.document.Modified() {
		t.Fatalf("undo: got %q, modified=%v", got, a.document.Modified())
	}
	key(tcell.KeyCtrlY, 0)
	key(tcell.KeyF2, 0)
	if disk, err := os.ReadFile(path); err != nil || string(disk) != "\ufeff"+want {
		t.Fatalf("save: %q, %v", disk, err)
	}
	if a.document.Modified() {
		t.Fatal("saved document is still marked modified")
	}
}

func TestTerminalCRLFNewlineIsUndoable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "crlf.txt")
	if err := os.WriteFile(path, []byte("one\r\ntwo"), 0600); err != nil {
		t.Fatal(err)
	}
	a, r, key := terminal(t)
	a.OpenInitial(path)
	r.area.Select(len("one"), len("one"))
	key(tcell.KeyEnter, 0)
	if got := a.document.Text(); got != "one\r\n\r\ntwo" {
		t.Fatalf("insert newline: %q", got)
	}
	key(tcell.KeyRune, 'X')
	if got := a.document.Text(); got != "one\r\nX\r\ntwo" {
		t.Fatalf("typing after newline: %q", got)
	}
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != "one\r\n\r\ntwo" {
		t.Fatalf("undo typing: %q", got)
	}
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != "one\r\ntwo" || a.document.Modified() {
		t.Fatalf("undo newline: %q, modified=%v", got, a.document.Modified())
	}
	key(tcell.KeyCtrlY, 0)
	key(tcell.KeyCtrlY, 0)
	key(tcell.KeyF2, 0)
	if disk, err := os.ReadFile(path); err != nil || string(disk) != "one\r\nX\r\ntwo" {
		t.Fatalf("save: %q, %v", disk, err)
	}
}

func TestTerminalNoopFormattingPreservesTypingUndoGroup(t *testing.T) {
	a, _, key := terminal(t)
	key(tcell.KeyRune, 'a')
	key(tcell.KeyCtrlG, 0)
	key(tcell.KeyRune, 'b')
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != "" {
		t.Fatalf("undo after unchanged formatting: got %q, want empty document", got)
	}
}

func TestTerminalUnsupportedFormattingPreservesTypingUndoGroup(t *testing.T) {
	path := filepath.Join(t.TempDir(), "document.md")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	a, _, key := terminal(t)
	a.OpenInitial(path)
	key(tcell.KeyRune, 'a')
	key(tcell.KeyCtrlG, 0)
	key(tcell.KeyEscape, 0)
	key(tcell.KeyRune, 'b')
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != "" {
		t.Fatalf("undo after unsupported formatting: got %q, want empty document", got)
	}
}

func TestTerminalFormatWithCtrlG(t *testing.T) {
	a, r, key := terminal(t)
	typeText(key, "Привет  ,мир !")
	before := a.document.Text()
	key(tcell.KeyCtrlG, 0)
	if got := r.area.GetText(); got != "Привет, мир!" || a.document.Text() != got {
		t.Fatalf("Ctrl+G: area=%q document=%q", got, a.document.Text())
	}
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != before {
		t.Fatalf("undo: got %q, want %q", got, before)
	}
}
