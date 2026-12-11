package editor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/document"
	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/lint"
)

func TestTerminalLintPreservesMixedLineEndings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mixed.txt")
	if err := os.WriteFile(path, []byte("программа\r\nпрограму  \nпрограмма"), 0600); err != nil {
		t.Fatal(err)
	}
	a, r, key := terminalWithLinter(t, lint.NewTextLinter(nil))
	a.OpenInitial(path)
	key(tcell.KeyF5, 0)
	if selected, _, _ := r.area.GetSelection(); selected != "програму" {
		t.Fatalf("highlighted: %q", selected)
	}
	key(tcell.KeyF9, 0)
	key(tcell.KeyEnter, 0)
	if a.dialog {
		key(tcell.KeyEscape, 0)
	}
	key(tcell.KeyCtrlG, 0)
	key(tcell.KeyF2, 0)
	data, err := os.ReadFile(path)
	if err != nil || !strings.HasPrefix(string(data), "программа\r\n") || !strings.HasSuffix(string(data), "\nпрограмма") {
		t.Fatalf("save: %q, %v", data, err)
	}
}

func terminalWithLinter(t *testing.T, linter lint.Linter) (*AppContext, *Renderer, func(tcell.Key, rune)) {
	t.Helper()
	r := NewRenderer()
	screen := tcell.NewSimulationScreen("UTF-8")
	r.app.SetScreen(screen)
	screen.SetSize(100, 30)
	t.Cleanup(screen.Fini)
	a := NewAppContext(document.NewFileSystemAPI(), r, linter, nil)
	r.app.SetFocus(r.area)
	draw := func() { r.pages.SetRect(0, 0, 100, 30); r.pages.Draw(screen); screen.Show() }
	draw()
	key := func(key tcell.Key, ch rune) {
		event := r.app.GetInputCapture()(tcell.NewEventKey(key, ch, tcell.ModNone))
		if event != nil {
			focus := r.app.GetFocus()
			if handler := focus.InputHandler(); handler != nil {
				handler(event, func(p tview.Primitive) { r.app.SetFocus(p) })
			}
		}
		draw()
	}
	return a, r, key
}

func TestTerminalLintHighlightsAndFixes(t *testing.T) {
	a, r, key := terminalWithLinter(t, lint.NewTextLinter(nil))
	typeText(key, "програму")
	key(tcell.KeyF5, 0)
	if r.errCount != 1 || len(r.diagnostics) != 1 {
		t.Fatalf("diagnostics not shown: %d", r.errCount)
	}
	if sel, _, _ := r.area.GetSelection(); sel != "програму" {
		t.Fatalf("error not highlighted: %q", sel)
	}

	key(tcell.KeyF9, 0)
	if !a.dialog {
		t.Fatal("fix dropdown not opened")
	}
	key(tcell.KeyEnter, 0)

	if !a.dialog {
		t.Fatal("missing 'no errors' message")
	}
	key(tcell.KeyEscape, 0)
	if a.document.Text() == "програму" {
		t.Fatal("fix not applied")
	}
	if r.errCount != 0 {
		t.Fatal("recheck did not run")
	}
}

func TestTerminalLintNoErrorsAndSkip(t *testing.T) {
	a, r, key := terminalWithLinter(t, lint.NewTextLinter(nil))
	typeText(key, "программа")
	key(tcell.KeyF5, 0)
	if !a.dialog || r.errCount != 0 {
		t.Fatal("missing 'no errors' message")
	}
	key(tcell.KeyEscape, 0)

	typeText(key, " програму")
	key(tcell.KeyF5, 0)
	if r.errCount != 1 {
		t.Fatalf("diagnostics not shown: %d", r.errCount)
	}
	key(tcell.KeyF9, 0)

	sugg := len(a.suggestions(0))
	for i := 0; i < sugg; i++ {
		key(tcell.KeyRight, 0)
	}
	key(tcell.KeyEnter, 0)
	diags := a.document.Diagnostics()
	if len(diags) != 1 || !diags[0].Skipped {
		t.Fatal("error not skipped")
	}
	if a.document.Text() != "программа програму" {
		t.Fatalf("skip changed text: %q", a.document.Text())
	}
}

func TestTerminalLintNavigation(t *testing.T) {
	_, r, key := terminalWithLinter(t, lint.NewTextLinter(nil))
	typeText(key, "абвгд ежзик")
	key(tcell.KeyF5, 0)
	if r.errCount != 2 {
		t.Fatalf("expected 2 errors, got %d", r.errCount)
	}
	if sel, _, _ := r.area.GetSelection(); sel != "абвгд" {
		t.Fatalf("first error selected: %q", sel)
	}
	key(tcell.KeyF7, 0)
	if sel, _, _ := r.area.GetSelection(); sel != "ежзик" {
		t.Fatalf("next error: %q", sel)
	}
	key(tcell.KeyF7, 0)
	if sel, _, _ := r.area.GetSelection(); sel != "абвгд" {
		t.Fatalf("wrap to first: %q", sel)
	}
	key(tcell.KeyF8, 0)
	if sel, _, _ := r.area.GetSelection(); sel != "ежзик" {
		t.Fatalf("prev error: %q", sel)
	}
}

func TestTerminalLintFailureDoesNotBlock(t *testing.T) {
	a, _, key := terminalWithLinter(t, &fakeLinter{result: lint.Result{Success: false, ErrorMessage: "сбой"}})
	typeText(key, "текст")
	key(tcell.KeyF5, 0)
	if !a.dialog {
		t.Fatal("failure not notified")
	}
	key(tcell.KeyEscape, 0)
	key(tcell.KeyRune, '!')
	if a.document.Text() != "текст!" {
		t.Fatal("editing blocked after linter failure")
	}
}

func TestTerminalLintListEnterOpensDialog(t *testing.T) {
	a, _, key := terminalWithLinter(t, lint.NewTextLinter(nil))
	typeText(key, "програму")
	key(tcell.KeyF5, 0)
	key(tcell.KeyTab, 0)
	if !a.dialog {
		t.Fatal("tab did not open error list")
	}
	key(tcell.KeyEnter, 0)

	if !a.dialog {
		t.Fatal("list enter did not open fix dropdown")
	}
	key(tcell.KeyEscape, 0)
	if a.dialog {
		t.Fatal("escape did not close dropdown")
	}
}

func TestTerminalLintMarksAllErrors(t *testing.T) {
	a, r, key := terminalWithLinter(t, lint.NewTextLinter(nil))
	typeText(key, "програму программа тескт")
	key(tcell.KeyF5, 0)

	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(100, 30)
	marked := func() string {
		r.pages.SetRect(0, 0, 100, 30)
		r.pages.Draw(screen)
		var b strings.Builder
		for col := 1; col <= 24; col++ {
			mainc, _, style, _ := screen.GetContent(col, 1)
			if fg, _, _ := style.Decompose(); fg == lintMarkColor {
				b.WriteRune(mainc)
			} else {
				b.WriteRune('.')
			}
		}
		return b.String()
	}
	if got := marked(); got != "програму...........тескт" {
		t.Fatalf("marked after lint: %q", got)
	}
	if selected, _, _ := r.area.GetSelection(); selected != "програму" {
		t.Fatalf("selection changed by marking: %q", selected)
	}

	a.skipError(0)
	if got := marked(); got != "...................тескт" {
		t.Fatalf("marked after skip: %q", got)
	}

	key(tcell.KeyRune, '!')
	if got := marked(); strings.ContainsAny(got, "програмутескт") {
		t.Fatalf("mark kept after edit: %q", got)
	}
}
