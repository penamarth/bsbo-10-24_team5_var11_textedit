package editor

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/lint"
)

func TestTerminalDialogCancellation(t *testing.T) {
	dialogs := []struct {
		name string
		keys []tcell.Key
	}{
		{"path", []tcell.Key{tcell.KeyF2}},
		{"unsaved", []tcell.Key{tcell.KeyF4}},
		{"message", []tcell.Key{tcell.KeyF1}},
		{"errors", []tcell.Key{tcell.KeyF5, tcell.KeyTab}},
		{"fix", []tcell.Key{tcell.KeyF5, tcell.KeyF9}},
	}
	for _, dialog := range dialogs {
		for _, cancel := range []tcell.Key{tcell.KeyEscape, tcell.KeyCtrlC} {
			t.Run(dialog.name+"/"+tcell.KeyNames[cancel], func(t *testing.T) {
				a, r, key := terminalWithLinter(t, lint.NewTextLinter(nil))
				typeText(key, "програму")
				for _, k := range dialog.keys {
					key(k, 0)
				}
				if !a.dialog {
					t.Fatal("dialog not opened")
				}
				key(cancel, 0)
				if a.dialog || r.pages.HasPage("dialog") || r.app.GetFocus() != r.area {
					t.Fatal("cancellation did not close the dialog and restore editor focus")
				}
				if a.document.Text() != "програму" || !a.document.Modified() {
					t.Fatal("cancellation changed the document")
				}
			})
		}
	}
}

func TestTerminalDialogBlocksEditorCommands(t *testing.T) {
	a, r, key := terminal(t)
	typeText(key, "важно")
	key(tcell.KeyF3, 0)
	_, dialog := r.pages.GetFrontPage()
	focus := r.app.GetFocus()
	for k := tcell.KeyF1; k <= tcell.KeyF10; k++ {
		key(k, 0)
		_, current := r.pages.GetFrontPage()
		if !a.dialog || current != dialog || r.app.GetFocus() != focus {
			t.Fatalf("%s changed the active dialog", tcell.KeyNames[k])
		}
		if a.document.Text() != "важно" || a.document.Path() != "" {
			t.Fatalf("%s changed the document", tcell.KeyNames[k])
		}
	}
}

func TestTerminalEmptyPathAndCancelButton(t *testing.T) {
	a, r, key := terminal(t)
	typeText(key, "важно")
	key(tcell.KeyF2, 0)
	_, dialog := r.pages.GetFrontPage()
	for _, k := range []tcell.Key{tcell.KeyEnter, tcell.KeyTab, tcell.KeyEnter} {
		key(k, 0)
		_, current := r.pages.GetFrontPage()
		if !a.dialog || current != dialog || a.document.Path() != "" {
			t.Fatal("empty path submitted or dismissed the form")
		}
	}
	key(tcell.KeyTab, 0)
	key(tcell.KeyEnter, 0)
	if a.dialog || r.app.GetFocus() != r.area || a.document.Text() != "важно" {
		t.Fatal("Cancel button did not preserve the document and restore focus")
	}
}

func TestTerminalCopyPaste(t *testing.T) {
	a, r, key := terminal(t)
	typeText(key, "текст")
	r.area.Select(0, len("текст"))
	key(tcell.KeyCtrlC, 0)
	if a.dialog || a.document.Text() != "текст" {
		t.Fatal("copy changed the document or opened a dialog")
	}
	key(tcell.KeyCtrlV, 0)
	if a.document.Text() != "тексттекст" {
		t.Fatalf("clipboard was not copied: %q", a.document.Text())
	}
}

func TestTerminalRefreshPreservesDiagnostics(t *testing.T) {
	a, r, key := terminalWithLinter(t, lint.NewTextLinter(nil))
	typeText(key, "програму")
	key(tcell.KeyF5, 0)
	a.refresh(true)
	if a.currentError != 0 || len(a.document.Diagnostics()) != 1 || r.errCount != 1 {
		t.Fatal("rendering triggered a document edit and cleared diagnostics")
	}
}

func TestTerminalErrorListHighlightsAndSelects(t *testing.T) {
	a, r, key := terminalWithLinter(t, lint.NewTextLinter(nil))
	typeText(key, "абвгд ежзик")
	key(tcell.KeyF5, 0)
	key(tcell.KeyTab, 0)
	key(tcell.KeyDown, 0)
	if selected, _, _ := r.area.GetSelection(); selected != "ежзик" {
		t.Fatalf("list navigation did not highlight the second error: %q", selected)
	}
	key(tcell.KeyEnter, 0)
	if a.currentError != 1 || !a.dialog {
		t.Fatal("list selection did not open the second error")
	}
	_, dialog := r.pages.GetFrontPage()
	if modal, ok := dialog.(*tview.Modal); !ok || !modal.HasFocus() {
		t.Fatal("focus was not transferred to the fix dialog")
	}
	key(tcell.KeyEscape, 0)
	if a.dialog || r.app.GetFocus() != r.area {
		t.Fatal("fix cancellation did not restore editor focus")
	}
}

func TestTerminalAnchoredFixCallbacks(t *testing.T) {
	for _, action := range []tcell.Key{tcell.KeyEnter, tcell.KeyEscape, tcell.KeyCtrlC} {
		t.Run(tcell.KeyNames[action], func(t *testing.T) {
			a, r, key := terminal(t)
			choice := -1
			a.dialog = true
			r.chooseFixAnchored("ошбка", []string{"ошибка"}, a.completeChoice(func(index int) {
				if a.dialog || r.app.GetFocus() != r.area {
					t.Fatal("continuation ran before dismissal")
				}
				choice = index
			}))
			key(action, 0)
			if a.dialog || r.app.GetFocus() != r.area {
				t.Fatal("anchored menu did not close")
			}
			if action == tcell.KeyEnter && choice != 0 {
				t.Fatal("anchored selection was not delivered")
			}
			if action != tcell.KeyEnter && choice != -1 {
				t.Fatal("cancellation invoked the continuation")
			}
		})
	}
}
