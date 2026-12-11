package editor

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/lsp"
)

func (a *AppContext) bindInput() {
	a.renderer.app.SetInputCapture(a.handleInput)
	a.renderer.area.SetChangedFunc(a.textChanged)
}

func (a *AppContext) textChanged() {
	if !a.renderer.updating {
		a.SetText(a.renderer.area.GetText())
	}
}

func (a *AppContext) handleInput(event *tcell.EventKey) *tcell.EventKey {
	if !a.dialog {
		a.inputGeneration++
		a.renderer.refreshStatus()
	}
	if event.Key() == tcell.KeyCtrlC {
		if a.dialog {
			a.dismiss()
			return nil
		}
		return tcell.NewEventKey(tcell.KeyCtrlQ, 0, tcell.ModNone)
	}
	if a.dialog {
		if event.Key() == tcell.KeyEscape {
			a.dismiss()
			return nil
		}
		return event
	}
	if event.Key() == tcell.KeyEnter && a.renderer.app.GetFocus() == a.renderer.area && a.document.Newline() == "\r\n" {
		a.renderer.replaceSelectionWithUndo("\r\n")
		return nil
	}
	if event.Key() == tcell.KeyTab && len(a.document.Diagnostics()) > 0 {
		a.showErrorList()
		return nil
	}
	if (event.Key() >= tcell.KeyF1 && event.Key() <= tcell.KeyF10) || event.Key() == tcell.KeyF12 {
		// End the current TextArea undo group before running a command.
		a.renderer.area.InputHandler()(event, func(p tview.Primitive) { a.renderer.app.SetFocus(p) })
	}
	switch event.Key() {
	case tcell.KeyF1:
		a.message("F2 — сохранить; F3 — открыть; F4 — новый\nF5 — проверить правописание; F7/F8 — ошибки; F9 — исправить\nF6 — сохранить как; F10 — выйти; Ctrl-G — форматировать; F12 — предпросмотр Typst\nCtrl-N / Ctrl-Space — дополнить Typst; Ctrl-R / F11 — подсказка Typst\nCtrl-Z — отменить; Ctrl-Y — повторить\nShift + стрелки — выделение\nCtrl-C / Ctrl-X / Ctrl-V — внутренний буфер\nTab — список ошибок; Escape — отменить диалог")
	case tcell.KeyF2:
		a.Save()
	case tcell.KeyF3:
		a.Open()
	case tcell.KeyF4:
		a.New()
	case tcell.KeyF5:
		a.Lint()
	case tcell.KeyF6:
		a.SaveAs()
	case tcell.KeyF7:
		a.NextError()
	case tcell.KeyF8:
		a.PrevError()
	case tcell.KeyF9:
		a.FixError()
	case tcell.KeyF10:
		a.Quit()
	case tcell.KeyCtrlG:
		a.Format()
	case tcell.KeyCtrlN, tcell.KeyCtrlSpace:
		a.requestLSP(lsp.Complete)
	case tcell.KeyCtrlR, tcell.KeyF11:
		a.requestLSP(lsp.Hover)
	case tcell.KeyF12:
		a.TogglePreview()
	default:
		return event
	}
	return nil
}

func (a *AppContext) dismiss() {
	a.dialog = false
	a.renderer.dismiss()
}

// Close the old dialog before its continuation can open another one.
func (a *AppContext) completeChoice(done func(int)) func(int) {
	return func(index int) {
		a.dismiss()
		done(index)
	}
}

func (a *AppContext) choose(message string, buttons []string, done func(int)) {
	a.dialog = true
	a.renderer.Choose(message, buttons, a.completeChoice(done))
}

func (a *AppContext) message(message string) {
	a.choose(message, []string{"ОК"}, func(int) {})
}

func (a *AppContext) chooseFix(word string, suggestions []string, done func(int)) {
	a.dialog = true
	a.renderer.ChooseFix(word, suggestions, a.completeChoice(done))
}

func (a *AppContext) askPath(title, initial string, done func(string)) {
	accept := func(path string) {
		if path == "" {
			return
		}
		a.dismiss()
		done(path)
	}
	input := func(event *tcell.EventKey, path string) *tcell.EventKey {
		if event.Key() == tcell.KeyEnter {
			accept(path)
			return nil
		}
		return event
	}
	a.dialog = true
	a.renderer.AskPath(title, initial, accept, a.dismiss, input)
}

func (a *AppContext) showErrorList() {
	a.dialog = true
	a.renderer.ShowErrorList(a.completeChoice(a.SelectError), a.focusError)
}

func (a *AppContext) Run() error {
	err := a.renderer.Run()
	a.cancelPreviewCompile()
	if a.language != nil {
		<-a.closeLSP()
	}
	return err
}
