package editor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/calllog"
	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/document"
	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/lint"
)

func captureCalls(t *testing.T, action func()) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "editor.log")
	closeLog, err := calllog.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := closeLog(); err != nil {
			t.Error(err)
		}
	})
	action()
	if err := closeLog(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestDocumentCallLog(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "private-source.txt")
	if err := os.WriteFile(source, []byte("private document contents"), 0600); err != nil {
		t.Fatal(err)
	}
	d := document.New(document.NewFileSystemAPI())
	got := captureCalls(t, func() {
		if err := d.Open(source); err != nil {
			t.Fatal(err)
		}
		if err := d.Save(filepath.Join(dir, "saved.txt")); err != nil {
			t.Fatal(err)
		}
		if err := d.Open(filepath.Join(dir, "missing.txt")); err == nil {
			t.Fatal("missing file should fail")
		}
		if err := d.Save(""); err == nil {
			t.Fatal("empty save path should fail")
		}
	})
	want := "Document.Open(path string)\nFileSystemAPI.Read(doc *Document, path string)\n" +
		"Document.Save(path string)\nFileSystemAPI.Write(doc *Document, path string)\n" +
		"Document.Open(path string)\nFileSystemAPI.Read(doc *Document, path string)\n" +
		"Document.Save(path string)\nFileSystemAPI.Write(doc *Document, path string)\n"
	if got != want {
		t.Fatalf("call log = %q, want %q", got, want)
	}
}

func TestLintAndFixCallLog(t *testing.T) {
	a := NewAppContext(document.NewFileSystemAPI(), NewRenderer(), lint.NewTextLinter([]string{"программа"}), nil)
	got := captureCalls(t, func() {
		a.SetText("програму")
		a.Lint()
		a.FixError()
		a.dismiss()
		a.applyFix(0, "программа")
	})
	if a.document.Text() != "программа" || len(a.document.Diagnostics()) != 0 {
		t.Fatal("fix did not update the document and diagnostics")
	}
	// Editing, getters, UI refreshes and wrappers must not add noise to the log.
	want := []string{
		"AppContext.Lint()",
		"TextLinter.Check(doc *document.Document, opts Options)",
		"AppContext.FixError()",
		"TextLinter.Suggest(word string, max int)",
		"Document.ApplyFix(index int, replacement string)",
		"TextLinter.Check(doc *document.Document, opts Options)",
	}
	if expected := strings.Join(want, "\n") + "\n"; got != expected {
		t.Fatalf("call log = %q, want %q", got, expected)
	}
	if strings.Contains(got, "програм") {
		t.Fatal("document contents leaked into the log")
	}
}

func TestFailedLintAndFixCallLog(t *testing.T) {
	a := NewAppContext(document.NewFileSystemAPI(), NewRenderer(), nil, nil)
	got := captureCalls(t, func() {
		a.Lint()
		if !a.dialog {
			t.Fatal("missing linter should show an error")
		}
		if err := a.document.ApplyFix(-1, "private replacement"); err == nil {
			t.Fatal("invalid diagnostic should fail")
		}
	})
	want := "AppContext.Lint()\nDocument.ApplyFix(index int, replacement string)\n"
	if got != want {
		t.Fatalf("call log = %q, want %q", got, want)
	}
}

func TestFormatAndCanceledSaveCallLog(t *testing.T) {
	a := NewAppContext(document.NewFileSystemAPI(), NewRenderer(), nil, nil)
	got := captureCalls(t, func() {
		a.SetText("private text  ")
		a.Format()
		a.Save()
		a.dismiss()
		a.SaveAs()
		a.dismiss()
	})
	want := "AppContext.Format()\nTextFormatter.Format(doc *document.Document)\nAppContext.Save()\nAppContext.SaveAs()\n"
	if got != want {
		t.Fatalf("call log = %q, want %q", got, want)
	}
}
