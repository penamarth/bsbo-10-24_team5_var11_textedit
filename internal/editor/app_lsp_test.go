package editor

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/document"
	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/lsp"
)

type delayedLanguageServer struct {
	reply     func(lsp.Result, error)
	closed    bool
	requested *document.Document
	updated   *document.Document
}

func (s *delayedLanguageServer) Request(doc *document.Document, _ int, _ lsp.Method, reply func(lsp.Result, error)) {
	s.reply = reply
	s.requested = doc
}
func (s *delayedLanguageServer) Update(doc *document.Document) { s.updated = doc }
func (s *delayedLanguageServer) Close() <-chan struct{} {
	s.closed = true
	done := make(chan struct{})
	close(done)
	return done
}

func TestTerminalDelayedLanguageResult(t *testing.T) {
	a, r, key := terminal(t)
	r.syncUI = true
	server := new(delayedLanguageServer)
	a.language, a.languageDoc = server, a.document
	typeText(key, "#heading")
	updated := server.updated
	key(tcell.KeyF11, 0)
	requested := server.requested
	key(tcell.KeyRune, 'x')
	if requested == a.document || updated == a.document || requested.Text() != "#heading" || updated.Text() != "#heading" || server.updated.Text() != "#headingx" {
		t.Fatal("LSP did not receive independent snapshots of the current document")
	}
	key(tcell.KeyCtrlZ, 0)
	key(tcell.KeyF11, 0)
	key(tcell.KeyLeft, 0)
	server.reply(lsp.Result{Hint: "stale"}, nil)
	if a.dialog {
		t.Fatal("stale hover appeared after cursor movement")
	}
	key(tcell.KeyF11, 0)
	key(tcell.KeyRune, 'x')
	key(tcell.KeyCtrlZ, 0)
	server.reply(lsp.Result{Hint: "stale"}, nil)
	if a.dialog {
		t.Fatal("stale hover appeared after edit and undo")
	}
	key(tcell.KeyCtrlSpace, 0)
	oldReply := server.reply
	key(tcell.KeyCtrlR, 0)
	oldReply(lsp.Result{}, errors.New("stale"))
	if strings.Contains(r.status.GetText(false), "stale") {
		t.Fatal("superseded error appeared")
	}
	before := a.document.Text()
	server.reply(lsp.Result{Hint: "полная подсказка"}, nil)
	if !a.dialog || r.app.GetFocus().(*tview.TextView).GetText(false) != "полная подсказка" {
		t.Fatal("hover missing")
	}
	key(tcell.KeyEscape, 0)
	key(tcell.KeyCtrlSpace, 0)
	server.reply(lsp.Result{}, nil)
	if a.dialog || !strings.Contains(r.status.GetText(false), "Вариантов") {
		t.Fatal("empty list")
	}
	key(tcell.KeyCtrlSpace, 0)
	server.reply(lsp.Result{}, errors.New("test error"))
	if !strings.Contains(r.status.GetText(false), "test error") || a.document.Text() != before {
		t.Fatal("failure handling")
	}
	key(tcell.KeyF11, 0)
	reply := server.reply
	path := filepath.Join(t.TempDir(), "different.txt")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	a.OpenInitial(path)
	reply(lsp.Result{Hint: "stale"}, nil)
	key(tcell.KeyCtrlSpace, 0)
	if !server.closed || a.language != nil || a.dialog || a.document.Text() != "" {
		t.Fatal("document switch did not invalidate LSP session")
	}
}

func TestTerminalTinymist(t *testing.T) {
	if _, err := exec.LookPath("tinymist"); err != nil {
		t.Skip("tinymist not in PATH")
	}
	r := NewRenderer()
	screen := tcell.NewSimulationScreen("UTF-8")
	r.app.SetScreen(screen)
	screen.SetSize(100, 30)
	a := NewAppContext(document.NewFileSystemAPI(), r, nil, nil)
	r.app.SetFocus(r.area)
	stopped := make(chan error, 1)
	go func() { stopped <- a.Run() }()
	t.Cleanup(func() {
		r.app.QueueUpdate(r.Stop)
		if err := <-stopped; err != nil {
			t.Error(err)
		}
	})
	key := func(k tcell.Key, ch rune) { r.app.QueueEvent(tcell.NewEventKey(k, ch, tcell.ModNone)) }
	wait := func(check func() bool) {
		t.Helper()
		deadline := time.Now().Add(35 * time.Second)
		for {
			var ok bool
			var status string
			r.app.QueueUpdate(func() { ok = check(); status = r.status.GetText(false) })
			if ok {
				return
			}
			if strings.Contains(status, "недоступна") || time.Now().After(deadline) {
				t.Fatalf("editor did not reach expected state: %s", status)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	typeText(key, "#hea")
	key(tcell.KeyCtrlSpace, 0)
	wait(func() bool { return a.dialog })
	key(tcell.KeyEscape, 0)
	wait(func() bool { return !a.dialog && a.document.Text() == "#hea" })
	key(tcell.KeyCtrlN, 0)
	wait(func() bool { return a.dialog })
	var index int
	r.app.QueueUpdate(func() {
		list := r.app.GetFocus().(*tview.List)
		index = -1
		for i := 0; i < list.GetItemCount(); i++ {
			if label, _ := list.GetItemText(i); label == "heading" {
				index = i
				break
			}
		}
	})
	if index < 0 {
		t.Fatal("heading missing from completion menu")
	}
	for range index {
		key(tcell.KeyDown, 0)
	}
	key(tcell.KeyEnter, 0)
	wait(func() bool { return a.document.Text() == "#heading()" && r.CursorPos() == len("#heading(") })
	key(tcell.KeyCtrlZ, 0)
	wait(func() bool { return a.document.Text() == "#hea" })
}
