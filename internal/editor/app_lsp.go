package editor

import (
	"crypto/rand"
	"path/filepath"
	"strings"

	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/calllog"
	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/document"
	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/lsp"
)

type languageSession interface {
	Update(*document.Document)
	Request(*document.Document, int, lsp.Method, func(lsp.Result, error))
	Close() <-chan struct{}
}

// A new document, or Save As with a different path, needs a fresh server
// workspace even when its source happens to be identical to the previous one.
func (a *AppContext) syncLSP() {
	if a.language == nil {
		return
	}
	if a.languageDoc != a.document || a.languagePath != a.document.Path() {
		a.closeLSP()
		return
	}
	snapshot := *a.document
	a.language.Update(&snapshot)
}

func (a *AppContext) closeLSP() <-chan struct{} {
	done := a.language.Close()
	a.language = nil
	a.languageDoc = nil
	return done
}

func (a *AppContext) requestLSP(method lsp.Method) {
	calllog.Call("AppContext.requestLSP(method lsp.Method)")

	path := a.document.Path()
	if path != "" && !strings.EqualFold(filepath.Ext(path), ".typ") {
		a.renderer.status.SetText("Подсказки Typst доступны для файлов .typ и новых документов")
		return
	}
	_, pos, end := a.renderer.area.GetSelection()
	if pos != end {
		a.renderer.status.SetText("Для подсказки Typst установите курсор без выделения")
		return
	}
	if a.language == nil {
		a.languagePath = path
		if path == "" {
			var err error
			path, err = filepath.Abs(".textedit-" + rand.Text() + ".typ")
			if err != nil {
				a.message(err.Error())
				return
			}
		}
		a.language = lsp.NewSession(path)
		a.languageDoc = a.document
	}
	server, generation := a.language, a.inputGeneration
	snapshot := *a.document
	valid := func() bool {
		return a.language == server && a.inputGeneration == generation &&
			a.document.Text() == snapshot.Text() && a.renderer.CursorPos() == pos
	}
	a.renderer.status.SetText("Запрос к Tinymist…")
	server.Request(&snapshot, pos, method, func(result lsp.Result, err error) {
		a.renderer.QueueUpdateDraw(func() {
			if valid() && !a.dialog {
				a.showLanguageResult(method, result, err, &snapshot, valid)
			}
		})
	})
}

func (a *AppContext) showLanguageResult(method lsp.Method, result lsp.Result, err error, snapshot *document.Document, valid func() bool) {
	a.renderer.refreshStatus()
	if err != nil {
		a.renderer.status.SetText("Поддержка Typst недоступна: " + err.Error())
		return
	}
	if method == lsp.Hover {
		if strings.TrimSpace(result.Hint) == "" {
			a.renderer.status.SetText("Нет подсказки в этой позиции")
			return
		}
		a.dialog = true
		a.renderer.ShowHover(result.Hint)
		return
	}
	if len(result.Items) == 0 {
		a.renderer.status.SetText("Вариантов дополнения нет")
		return
	}
	a.dialog = true
	a.renderer.ChooseCompletion(result.Items, a.completeChoice(func(index int) {
		if !valid() {
			return
		}
		start, end, text, caret := result.Items[index].Replacement(snapshot)
		a.renderer.replaceRangeWithUndo(start, end, text)
		a.renderer.area.Select(caret, caret)
	}))
}
