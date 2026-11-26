package editor

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestDocumentDiagnosticsAreOwnedCopies(t *testing.T) {
	d := NewDocument(NewFileSystemAPI())
	input := []Diagnostic{{Start: 0, End: 2, Word: "я", Suggestions: []string{"мы"}}}
	d.SetDiagnostics(input)
	input[0].Word = "changed"
	input[0].Suggestions[0] = "changed"
	got := d.Diagnostics()
	if got[0].Word != "я" || got[0].Suggestions[0] != "мы" {
		t.Fatalf("input aliased: %+v", got)
	}
	got[0].Skipped = true
	got[0].Suggestions[0] = "changed"
	if next := d.Diagnostics(); next[0].Skipped || next[0].Suggestions[0] != "мы" {
		t.Fatalf("output aliased: %+v", next)
	}
	suggestions := []string{"ты"}
	d.SetSuggestions(0, suggestions)
	suggestions[0] = "changed"
	d.SetSuggestions(-1, nil)
	d.SetSuggestions(1, nil)
	if got := d.Diagnostics()[0].Suggestions; len(got) != 1 || got[0] != "ты" {
		t.Fatalf("suggestions not owned: %v", got)
	}
}

func TestDocumentApplyFixClearsDiagnostics(t *testing.T) {
	d := NewDocument(NewFileSystemAPI())
	d.SetText("Я програму текст")
	d.SetDiagnostics([]Diagnostic{{Start: len("Я "), End: len("Я програму"), Word: "програму"}})
	if err := d.ApplyFix(0, "программа"); err != nil {
		t.Fatal(err)
	}
	if d.Text() != "Я программа текст" || len(d.Diagnostics()) != 0 || !d.Modified() {
		t.Fatalf("unexpected state: %q, %+v", d.Text(), d.Diagnostics())
	}
}

func TestDocumentApplyFixRejectsInvalidRanges(t *testing.T) {
	for _, tc := range []struct {
		name              string
		index, start, end int
	}{
		{"negative index", -1, 0, 2}, {"missing index", 1, 0, 2},
		{"negative start", 0, -1, 2}, {"reversed", 0, 2, 0},
		{"empty", 0, 2, 2}, {"past end", 0, 0, 20},
		{"start past end", 0, 20, 21},
		{"split rune start", 0, 1, 2}, {"split rune end", 0, 0, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := NewDocument(NewFileSystemAPI())
			d.SetText("я ты")
			d.SetDiagnostics([]Diagnostic{{Start: tc.start, End: tc.end}})
			before := d.Diagnostics()
			if err := d.ApplyFix(tc.index, "x"); err == nil {
				t.Fatal("invalid fix accepted")
			}
			if d.Text() != "я ты" || !reflect.DeepEqual(before, d.Diagnostics()) {
				t.Fatal("failed fix changed document")
			}
		})
	}
}

func TestDocumentSkipAndTextChange(t *testing.T) {
	d := NewDocument(NewFileSystemAPI())
	d.SetText("програму")
	d.SetDiagnostics([]Diagnostic{{Start: 0, End: len(d.Text())}})
	d.SkipError(-1)
	d.SkipError(1)
	d.SkipError(0)
	if !d.Diagnostics()[0].Skipped || d.Text() != "програму" {
		t.Fatal("skip changed text or did not mark diagnostic")
	}
	d.SetText("новый текст")
	if len(d.Diagnostics()) != 0 {
		t.Fatal("edit kept stale diagnostics")
	}
}

func TestDocumentOpenClearsDiagnosticsOnlyOnSuccess(t *testing.T) {
	d := NewDocument(NewFileSystemAPI())
	d.SetText("текст")
	d.SetDiagnostics([]Diagnostic{{Word: "текст"}})
	path := filepath.Join(t.TempDir(), "document.typ")
	if err := d.Open(path); err == nil || len(d.Diagnostics()) != 1 {
		t.Fatal("failed open lost diagnostics")
	}
	if err := os.WriteFile(path, []byte("новый текст"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := d.Open(path); err != nil {
		t.Fatal(err)
	}
	if len(d.Diagnostics()) != 0 {
		t.Fatal("successful open kept diagnostics")
	}
}
