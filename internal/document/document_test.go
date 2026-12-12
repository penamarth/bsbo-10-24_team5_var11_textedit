package document

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestDocumentRoundTrip(t *testing.T) {
	for _, original := range []string{"", "Привет", "Привет\n", "Первая\nВторая\n", "Первая\r\nВторая\r\n", "\ufeffТекст\r\n", "a\r\nb\nc"} {
		t.Run(original, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "текст.txt")
			if err := os.WriteFile(path, []byte(original), 0640); err != nil {
				t.Fatal(err)
			}
			files := NewFileSystemAPI()
			d := New()
			if err := files.Read(d, path); err != nil {
				t.Fatal(err)
			}
			if d.Modified() {
				t.Fatal("loaded document is dirty")
			}
			loaded := d.Text()
			d.SetText(loaded + "!")
			if !d.Modified() {
				t.Fatal("edit not tracked")
			}
			d.SetText(loaded)
			if d.Modified() {
				t.Fatal("restored document is dirty")
			}
			if err := files.Write(d, path); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != original {
				t.Fatalf("round trip: %q != %q", data, original)
			}
			info, _ := os.Stat(path)
			if info.Mode().Perm() != 0640 {
				t.Fatal("permissions changed")
			}
		})
	}
}

func TestEditedEncodingAndSaveAs(t *testing.T) {
	dir := t.TempDir()
	path, other := filepath.Join(dir, "source"), filepath.Join(dir, "copy")
	if err := os.WriteFile(path, []byte("\ufeffОдин\r\nДва"), 0600); err != nil {
		t.Fatal(err)
	}
	files := NewFileSystemAPI()
	d := New()
	if err := files.Read(d, path); err != nil {
		t.Fatal(err)
	}
	// SetText accepts the source as-is, including its line endings.
	d.SetText(d.Text() + "\r\nТри")
	if err := files.Write(d, other); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(other)
	if string(data) != "\ufeffОдин\r\nДва\r\nТри" {
		t.Fatalf("encoding changed: %q", data)
	}
	if d.Modified() || d.Path() != other {
		t.Fatal("save state incorrect")
	}
	data, _ = os.ReadFile(path)
	if string(data) != "\ufeffОдин\r\nДва" {
		t.Fatal("source changed on Save As")
	}
}

func TestApplyFixPreservesPastedLineEndings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mixed.txt")
	if err := os.WriteFile(path, []byte("one\r\ntwo"), 0600); err != nil {
		t.Fatal(err)
	}
	files := NewFileSystemAPI()
	d := New()
	if err := files.Read(d, path); err != nil {
		t.Fatal(err)
	}
	d.SetText("one\r\ntwo\nthree")
	d.SetDiagnostics([]Diagnostic{{Start: len("one\r\n"), End: len("one\r\ntwo")}})
	if err := d.ApplyFix(0, "TWO"); err != nil {
		t.Fatal(err)
	}
	if err := files.Write(d, path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "one\r\nTWO\nthree" {
		t.Fatalf("save: %q, %v", data, err)
	}
}

func TestFailuresPreserveDocument(t *testing.T) {
	files := NewFileSystemAPI()
	d := New()
	d.SetText("не терять")
	dir := t.TempDir()
	bad := filepath.Join(dir, "invalid")
	if err := os.WriteFile(bad, []byte{0xff}, 0600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{bad, filepath.Join(dir, "missing"), dir} {
		if err := files.Read(d, path); err == nil {
			t.Fatalf("expected read error for %s", path)
		}
		if d.Text() != "не терять" || !d.Modified() || d.Path() != "" {
			t.Fatal("failed open changed state")
		}
	}
	for _, path := range []string{"", dir, filepath.Join(dir, "missing", "file")} {
		if err := files.Write(d, path); err == nil {
			t.Fatalf("expected write error for %s", path)
		}
		if d.Text() != "не терять" || !d.Modified() || d.Path() != "" {
			t.Fatal("failed save changed state")
		}
	}
}

func TestNewDocumentAndSymlinkSave(t *testing.T) {
	files := NewFileSystemAPI()
	d := New()
	if d.Text() != "" || d.Path() != "" || d.Modified() {
		t.Fatal("invalid new document")
	}
	dir := t.TempDir()
	path, link := filepath.Join(dir, "file"), filepath.Join(dir, "link")
	d.SetText("строка\n")
	if err := files.Write(d, path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	if err := files.Read(d, link); err != nil {
		t.Fatal(err)
	}
	d.SetText("новая\n")
	if err := files.Write(d, link); err != nil {
		t.Fatal(err)
	}
	info, _ := os.Lstat(link)
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatal("symlink replaced")
	}
	data, _ := os.ReadFile(path)
	if !bytes.Equal(data, []byte("новая\n")) {
		t.Fatalf("wrong target contents: %q", data)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 2 {
		t.Fatal("temporary file leaked")
	}
}

func TestDocumentCopyPreservesState(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "source.typ")
	if err := os.WriteFile(path, []byte("\xef\xbb\xbfold\r\n"), 0600); err != nil {
		t.Fatal(err)
	}
	files := NewFileSystemAPI()
	d := New()
	if err := files.Read(d, path); err != nil {
		t.Fatal(err)
	}
	d.SetText("unsaved\r\n")
	d.SetDiagnostics([]Diagnostic{{Word: "unsaved", Suggestions: []string{"saved"}}})
	snapshot := *d
	d.SkipError(0)
	d.SetSuggestions(0, []string{"other"})
	d.SetText("new")
	if err := files.Write(d, filepath.Join(dir, "other.typ")); err != nil {
		t.Fatal(err)
	}

	if snapshot.Text() != "unsaved\r\n" || snapshot.Path() != path || snapshot.Newline() != "\r\n" || !snapshot.Modified() {
		t.Fatal("snapshot lost the document's text or file state")
	}
	if got := snapshot.Diagnostics(); len(got) != 1 || got[0].Skipped || !slices.Equal(got[0].Suggestions, []string{"saved"}) {
		t.Fatalf("snapshot diagnostics changed: %+v", got)
	}
}
