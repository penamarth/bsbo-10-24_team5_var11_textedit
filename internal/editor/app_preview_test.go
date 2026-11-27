package editor

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/preview"
)

type fakeCompiler struct {
	res preview.Result
	err error
}

func (f *fakeCompiler) Compile(_ context.Context, _ string) (preview.Result, error) {
	return f.res, f.err
}

func TestTerminalPreviewToggleAndRender(t *testing.T) {
	a, r, key := terminal(t)
	r.syncUI = true
	a.compiler = &fakeCompiler{res: preview.Result{Success: true, Content: "[#ffffff:#000000]▀[-:-]"}}

	key(tcell.KeyF12, 0)
	if !a.previewOpen {
		t.Fatal("preview did not open on F12")
	}

	time.Sleep(20 * time.Millisecond)
	if !strings.Contains(r.preview.GetText(false), "▀") {
		t.Fatalf("preview content not rendered: %q", r.preview.GetText(false))
	}

	key(tcell.KeyF12, 0)
	if a.previewOpen || r.preview.GetText(false) != "" {
		t.Fatal("preview did not close cleanly on second F12")
	}
}

func TestTerminalPreviewHandlesErrorsGracefully(t *testing.T) {
	a, r, key := terminal(t)
	r.syncUI = true
	a.compiler = &fakeCompiler{err: errors.New("typst not found")}

	key(tcell.KeyF12, 0)
	time.Sleep(20 * time.Millisecond)
	if !strings.Contains(r.preview.GetText(false), "typst not found") {
		t.Fatalf("system error not shown: %q", r.preview.GetText(false))
	}
}
