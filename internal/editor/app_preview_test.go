package editor

import (
	"context"
	"errors"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/document"
	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/preview"
)

type fakeCompiler struct {
	res preview.Result
	err error
}

func (f *fakeCompiler) Compile(_ context.Context, _ *document.Document) (preview.Result, error) {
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

type compilerFunc func(context.Context, *document.Document) (preview.Result, error)

func (f compilerFunc) Compile(ctx context.Context, doc *document.Document) (preview.Result, error) {
	return f(ctx, doc)
}

func TestPreviewDiscardsCanceledDocumentSnapshot(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		type job struct {
			ctx context.Context
			doc *document.Document
		}
		started := make(chan job)
		finish := make(chan struct{})
		compiler := compilerFunc(func(ctx context.Context, doc *document.Document) (preview.Result, error) {
			started <- job{ctx: ctx, doc: doc}
			<-finish
			return preview.Result{Success: true, Content: doc.Text()}, nil
		})
		r := NewRenderer()
		r.syncUI = true
		a := NewAppContext(document.NewFileSystemAPI(), r, nil, compiler)
		a.SetText("old")
		a.TogglePreview()
		old := <-started

		a.SetText("new")
		if old.ctx.Err() == nil || old.doc == a.document || old.doc.Text() != "old" {
			t.Fatal("editing did not cancel the old compile and preserve its snapshot")
		}
		finish <- struct{}{}
		synctest.Wait()
		if got := r.preview.GetText(false); strings.Contains(got, "old") {
			t.Fatalf("canceled preview rendered: %q", got)
		}

		current := <-started
		if current.doc.Text() != "new" {
			t.Fatalf("latest snapshot contains %q", current.doc.Text())
		}
		finish <- struct{}{}
		synctest.Wait()
		if got := r.preview.GetText(false); got != "new" {
			t.Fatalf("latest preview = %q", got)
		}
		a.ClosePreview()
	})
}
