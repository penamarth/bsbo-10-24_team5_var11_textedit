package editor

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/calllog"
	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/document"
	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/lsp"
)

type Renderer struct {
	app         *tview.Application
	pages       *tview.Pages
	area        *lintArea
	status      *tview.TextView
	editorCol   *tview.Flex
	preview     *tview.TextView
	root        *tview.Flex
	diagnostics []document.Diagnostic
	errCount    int
	state       string
	path        string
	modified    bool
	updating    bool
	syncUI      bool
}

func NewRenderer() *Renderer {
	r := &Renderer{
		app:     tview.NewApplication(),
		pages:   tview.NewPages(),
		area:    newLintArea(),
		status:  tview.NewTextView(),
		preview: tview.NewTextView().SetDynamicColors(true).SetScrollable(true).SetWrap(true),
	}
	r.area.SetBorder(true)
	r.area.SetPlaceholder("Введите текст…")
	r.preview.SetBorder(true).SetTitle(" Предпросмотр Typst ")

	help := tview.NewTextView().SetText("F1 Справка · F2 Сохранить · F3 Открыть · F4 Новый · F5 Проверка · F6 Сохранить как · F7/F8 Ошибки · F9 Исправить · F10 Выход · Ctrl-G Форматировать · Ctrl-N Дополнить · Ctrl-R Подсказка · F12 Превью")
	r.editorCol = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(r.area, 0, 1, true).AddItem(r.status, 1, 0, false).AddItem(help, 2, 0, false)
	r.root = tview.NewFlex().AddItem(r.editorCol, 0, 1, true)
	r.pages.AddPage("editor", r.root, true, true)
	r.app.SetRoot(r.pages, true).EnablePaste(true)
	return r
}

func (r *Renderer) Render(doc *document.Document, replace bool) {
	path, modified := doc.Path(), doc.Modified()
	if replace {
		r.updating = true
		r.area.SetText(doc.Text(), false)
		r.updating = false
	}
	name := "Без имени"
	if path != "" {
		name = filepath.Base(path)
	}
	if modified {
		name += " *"
	}
	r.area.SetTitle(" " + tview.Escape(name) + " ")
	r.state = "Сохранён"
	if path == "" {
		r.state = "Новый документ"
	}
	if modified {
		r.state = "Есть несохранённые изменения"
	}
	r.path = path
	r.modified = modified
	r.refreshStatus()
}

// replaceWithUndo applies the whole buffer as an edit between undo groups.
func (r *Renderer) replaceWithUndo(text string) {
	r.replaceRangeWithUndo(0, len(r.area.GetText()), text)
}

func (r *Renderer) replaceSelectionWithUndo(text string) {
	_, start, end := r.area.GetSelection()
	r.replaceRangeWithUndo(start, end, text)
}

func (r *Renderer) replaceRangeWithUndo(start, end int, text string) {
	endGroup := func() {
		event := tcell.NewEventKey(tcell.KeyCtrlG, 0, tcell.ModNone)
		r.area.InputHandler()(event, func(p tview.Primitive) { r.app.SetFocus(p) })
	}
	endGroup()
	r.area.Replace(start, end, text)
	endGroup()
}

func (r *Renderer) refreshStatus() {
	line := r.state + "  " + r.path
	if r.errCount > 0 {
		line += fmt.Sprintf("  ·  Ошибок: %d (Tab — список)", r.errCount)
	}
	r.status.SetText(line)
}

func (r *Renderer) ShowDiagnostics(doc *document.Document) {
	diagnostics := doc.Diagnostics()
	r.diagnostics = diagnostics
	r.errCount = len(diagnostics)
	marks := make([][2]int, 0, len(diagnostics))
	for _, v := range diagnostics {
		if !v.Skipped {
			marks = append(marks, [2]int{v.Start, v.End})
		}
	}
	r.area.setMarks(marks)
	r.refreshStatus()
}

func (r *Renderer) HighlightError(index, start, end int) {
	r.area.Select(start, end)
}

func (r *Renderer) CursorPos() int {
	_, start, _ := r.area.GetSelection()
	return start
}

const fixMenuAnchored = false

func (r *Renderer) ChooseFix(word string, suggestions []string, done func(int)) {
	if fixMenuAnchored {
		r.chooseFixAnchored(word, suggestions, done)
		return
	}
	buttons := append(append([]string{}, suggestions...), "Пропустить", "Отмена")
	modal := tview.NewModal().SetText(tview.Escape("Ошибка: " + word)).AddButtons(buttons)
	modal.SetDoneFunc(func(index int, _ string) { done(index) })
	r.pages.AddPage("dialog", modal, true, true)
	r.app.SetFocus(modal)
}

func (r *Renderer) chooseFixAnchored(word string, suggestions []string, done func(int)) {
	list := tview.NewList()
	items := append(append([]string{}, suggestions...), "Пропустить", "Отмена")
	for i, item := range items {
		j := i
		list.AddItem(item, "", 0, func() { done(j) })
	}
	list.SetBorder(true).SetTitle(" " + tview.Escape(word) + " ")

	_, _, toRow, toCol := r.area.GetCursor()
	rowOff, colOff := r.area.GetOffset()
	ax, ay, aw, ah := r.area.GetInnerRect()
	w := len([]rune(word)) + 8
	for _, s := range items {
		if n := len([]rune(s)) + 6; n > w {
			w = n
		}
	}
	if w > 40 {
		w = 40
	}
	h := len(items) + 2
	if h > 10 {
		h = 10
	}
	x := ax + toCol - colOff
	if x+w > ax+aw {
		x = ax + aw - w
	}
	if x < ax {
		x = ax
	}
	y := ay + toRow - rowOff + 1
	if y+h > ay+ah {
		y = ay + toRow - rowOff - h
	}
	if y < ay {
		y = ay
	}
	grid := tview.NewGrid().SetColumns(x, w, 0).SetRows(y, h, 0).
		AddItem(list, 0, 1, 1, 1, 0, 0, true)
	r.pages.AddPage("dialog", grid, true, true)
	r.app.SetFocus(list)
}

func (r *Renderer) ShowErrorList(selected, changed func(int)) {
	list := tview.NewList()
	for i, v := range r.diagnostics {
		j, v := i, v
		label := fmt.Sprintf("%d. %s — %s", i+1, v.Word, v.Message)
		if v.Skipped {
			label += " (пропущена)"
		}
		list.AddItem(label, "", 0, func() { selected(j) })
	}
	list.SetBorder(true).SetTitle(" Ошибки ")
	list.SetChangedFunc(func(index int, _ string, _ string, _ rune) { changed(index) })

	h := len(r.diagnostics) + 2
	if h > 15 {
		h = 15
	}
	r.show(list, 50, h)
}

func (r *Renderer) show(primitive tview.Primitive, width, height int) {
	grid := tview.NewGrid().SetColumns(0, width, 0).SetRows(0, height, 0).
		AddItem(primitive, 1, 1, 1, 1, 0, 0, true)
	r.pages.AddPage("dialog", grid, true, true)
	r.app.SetFocus(primitive)
}

func (r *Renderer) dismiss() {
	r.pages.RemovePage("dialog")
	r.app.SetFocus(r.area)
}

// boundedModal keeps the start of a message and its buttons visible on resize.
// Its layout calculations mirror tview v0.42.0's Modal.Draw.
type boundedModal struct {
	*tview.Modal
	message      string
	buttonsWidth int
}

func (m *boundedModal) Draw(screen tcell.Screen) {
	width, height := screen.Size()
	width /= 3 // tview.Modal uses one third of the screen, or the buttons' width.
	if width < m.buttonsWidth {
		width = m.buttonsWidth
	}
	lines := tview.WordWrap(m.message, width)
	maxLines := height - 6 // tview.Modal reserves six rows for borders and buttons.
	if maxLines < 1 {
		maxLines = 1
	}
	if len(lines) > maxLines {
		if maxLines == 1 {
			line := []rune(lines[0])
			for len(line) > 0 && tview.TaggedStringWidth(string(line)+"…") > width {
				line = line[:len(line)-1]
			}
			lines = []string{string(line) + "…"}
		} else {
			lines = append(lines[:maxLines-1], "…")
		}
		m.Modal.SetText(strings.Join(lines, "\n"))
	} else {
		m.Modal.SetText(m.message)
	}
	m.Modal.Draw(screen)
}

func (r *Renderer) Choose(message string, buttons []string, done func(int)) {
	modal := &boundedModal{Modal: tview.NewModal(), message: tview.Escape(message), buttonsWidth: -2}
	for _, button := range buttons {
		modal.buttonsWidth += tview.TaggedStringWidth(button) + 6
	}
	modal.SetText(modal.message).AddButtons(buttons)
	modal.SetDoneFunc(func(index int, _ string) { done(index) })

	r.pages.AddPage("dialog", modal, true, true)
	r.app.SetFocus(modal)
}

// AskPath only builds the form and forwards widget events to the controller.
func (r *Renderer) AskPath(title, initial string, done func(string), cancel func(), input func(*tcell.EventKey, string) *tcell.EventKey) {
	form := tview.NewForm()
	form.AddInputField("Путь", initial, 0, nil, nil)
	field := form.GetFormItem(0).(*tview.InputField)
	form.AddButton("ОК", func() { done(field.GetText()) }).AddButton("Отмена", cancel)
	form.SetBorder(true).SetTitle(title)
	form.SetCancelFunc(cancel)
	field.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		return input(event, field.GetText())
	})
	r.show(form, 64, 7)
}

func (r *Renderer) OpenPreview() {
	r.root.AddItem(r.preview, 0, 1, false)
	r.preview.SetText("Компиляция...")
}

func (r *Renderer) ClosePreview() {
	r.root.RemoveItem(r.preview)
	r.preview.Clear()
}

func (r *Renderer) ShowPreview(content string) {
	calllog.Call("Renderer.ShowPreview(content string)")

	r.preview.SetText(content)
}

func (r *Renderer) ShowPreviewError(errText string) {
	calllog.Call("Renderer.ShowPreviewError(errText string)")

	r.preview.SetText("[red]" + tview.Escape(errText) + "[-]")
}

func (r *Renderer) QueueUpdateDraw(fn func()) {
	if r.syncUI {
		fn()
		return
	}
	r.app.QueueUpdateDraw(fn)
}

func (r *Renderer) Run() error { return r.app.Run() }
func (r *Renderer) Stop()      { r.app.Stop() }

func (r *Renderer) ChooseCompletion(items []lsp.Completion, done func(int)) {
	calllog.Call("Renderer.ChooseCompletion(items []lsp.Completion, done func(int))")

	list := tview.NewList().ShowSecondaryText(false)
	list.SetBorder(true).SetTitle(" Дополнения Typst · Enter / Esc ")
	for i, item := range items {
		list.AddItem(tview.Escape(item.Label), "", 0, func() { done(i) })
	}
	r.show(list, 58, min(len(items)+2, 16))
}

func (r *Renderer) ShowHover(text string) {
	calllog.Call("Renderer.ShowHover(text string)")

	view := tview.NewTextView().SetScrollable(true).SetWordWrap(true).SetText(text)
	view.SetBorder(true).SetTitle(" Подсказка Typst · Esc ")
	r.show(view, 68, 16)
}
