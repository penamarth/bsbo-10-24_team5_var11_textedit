package lsp

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/document"
)

func request(t *testing.T, s *Session, doc *document.Document, cursor int, method Method) (Result, error) {
	t.Helper()
	type answer struct {
		result Result
		err    error
	}
	replies := make(chan answer, 1)
	s.Request(doc, cursor, method, func(r Result, err error) { replies <- answer{r, err} })
	select {
	case reply := <-replies:
		return reply.result, reply.err
	case <-time.After(35 * time.Second):
		t.Fatal("no LSP reply")
	}
	return Result{}, nil
}

func TestMissingTinymist(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	session := NewSession(filepath.Join(t.TempDir(), "doc.typ"))
	defer session.Close()
	for range 2 {
		if _, err := request(t, session, documentWithText("#"), 1, Complete); err == nil {
			t.Fatal("expected a launch error")
		}
	}
}

func TestTinymist(t *testing.T) {
	if _, err := exec.LookPath("tinymist"); err != nil {
		t.Skip("tinymist not in PATH")
	}
	dir := t.TempDir()
	session := NewSession(filepath.Join(dir, "мой #документ.typ"))
	defer func() {
		select {
		case <-session.Close():
		case <-time.After(3 * time.Second):
			t.Error("Tinymist did not stop")
		}
	}()
	source := "Привет 🌍\r\n🌱 #hea"
	snapshot := documentWithText(source)
	result, err := request(t, session, snapshot, len(source), Complete)
	if err != nil {
		t.Fatal(err)
	}
	var completed string
	for _, c := range result.Items {
		if c.Label == "heading" {
			start, end, text, cursor := c.Replacement(snapshot)
			completed = source[:start] + text + source[end:]
			if completed != "Привет 🌍\r\n🌱 #heading()" || cursor != len(completed)-1 {
				t.Fatalf("completion: %q at %d", completed, cursor)
			}
			break
		}
	}
	if completed == "" {
		t.Fatalf("no heading in %+v", result.Items)
	}
	// The second query needs both the CRLF buffer and a previously unsaved edit.
	snapshot = documentWithText(completed)
	session.Update(snapshot)
	result, err = request(t, session, snapshot, strings.Index(completed, "heading")+2, Hover)
	if err != nil || strings.TrimSpace(result.Hint) == "" {
		t.Fatalf("hover: %q, %v", result.Hint, err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Fatalf("wrote into workspace: %v, %v", entries, err)
	}
}
