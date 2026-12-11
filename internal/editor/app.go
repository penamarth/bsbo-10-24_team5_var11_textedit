package editor

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/calllog"
	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/document"
	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/lint"
	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/preview"
)

type AppContext struct {
	document      *document.Document
	renderer      *Renderer
	files         *document.FileSystemAPI
	linter        lint.Linter
	formatters    map[string]Formatter
	lintOpts      lint.Options
	suggCache     map[string][]string
	dialog        bool
	currentError  int
	compiler      preview.Compiler
	previewOpen   bool
	previewTimer  *time.Timer
	previewCancel context.CancelFunc

	language        languageSession
	languageDoc     *document.Document
	languagePath    string
	inputGeneration uint64
}

func NewAppContext(files *document.FileSystemAPI, renderer *Renderer, linter lint.Linter, compiler preview.Compiler) *AppContext {
	a := &AppContext{
		files:    files,
		renderer: renderer,
		linter:   linter,
		formatters: map[string]Formatter{
			".txt": TextFormatter{},
			".typ": TypstFormatter{},
		},
		lintOpts:     lint.Options{Language: "ru"},
		currentError: -1,
		compiler:     compiler,
	}
	a.document = document.New(files)
	a.bindInput()
	a.refresh(true)
	return a
}

func (a *AppContext) refresh(replace bool) {
	a.inputGeneration++
	a.syncLSP()
	a.renderer.Render(a.document, replace)
}

func (a *AppContext) syncDiagnostics() {
	a.renderer.ShowDiagnostics(a.document)
}

func (a *AppContext) SetText(text string) {
	a.document.SetText(text)
	a.suggCache = nil
	a.currentError = -1
	a.syncDiagnostics()
	a.refresh(false)
	a.schedulePreview(previewDebounceDelay)
}

func (a *AppContext) OpenInitial(path string) { a.open(path) }

func (a *AppContext) open(path string) {
	d := document.New(a.files)
	if err := d.Open(path); err != nil {
		a.message(err.Error())
		return
	}
	a.document = d
	a.suggCache = nil
	a.currentError = -1
	a.syncDiagnostics()
	a.refresh(true)
	a.schedulePreview(previewDebounceDelay)
}

func (a *AppContext) New() {
	calllog.Call("AppContext.New()")

	a.guard(func() {
		a.document = document.New(a.files)
		a.suggCache = nil
		a.currentError = -1
		a.syncDiagnostics()
		a.refresh(true)
		a.schedulePreview(previewDebounceDelay)
	})
}

func (a *AppContext) Open() {
	calllog.Call("AppContext.Open()")

	a.askPath("Открыть файл", "", func(path string) {
		a.guard(func() { a.open(path) })
	})
}

func (a *AppContext) Save() {
	calllog.Call("AppContext.Save()")
	a.save(false, func() {})
}
func (a *AppContext) SaveAs() {
	calllog.Call("AppContext.SaveAs()")
	a.save(true, func() {})
}
func (a *AppContext) Quit() { a.guard(a.renderer.Stop) }

func (a *AppContext) Format() {
	calllog.Call("AppContext.Format()")

	extension := ".txt"
	if path := a.document.Path(); path != "" {
		extension = strings.ToLower(filepath.Ext(path))
	}
	formatter := a.formatters[extension]
	if formatter == nil {
		a.message("Для этого формата нет форматтера")
		return
	}
	formatted, err := formatter.Format(a.document)
	if err != nil {
		a.message(err.Error())
		return
	}
	if formatted != a.document.Text() {
		a.renderer.replaceWithUndo(formatted)
	}
}

func (a *AppContext) guard(continuation func()) {
	if !a.document.Modified() {
		continuation()
		return
	}
	a.choose("Есть несохранённые изменения.", []string{"Сохранить", "Не сохранять", "Отмена"}, func(index int) {
		switch index {
		case 0:
			a.save(false, continuation)
		case 1:
			continuation()
		}
	})
}

func (a *AppContext) save(as bool, continuation func()) {
	write := func(path string) {
		previousPath := a.document.Path()
		if err := a.document.Save(path); err != nil {
			a.message(err.Error())
			return
		}
		a.refresh(false)
		if a.document.Path() != previousPath {
			a.schedulePreview(previewDebounceDelay)
		}
		continuation()
	}
	if !as && a.document.Path() != "" {
		write(a.document.Path())
		return
	}
	a.askPath("Сохранить как", a.document.Path(), func(path string) {
		abs, err := filepath.Abs(path)
		if err != nil {
			a.message(err.Error())
			return
		}
		_, err = os.Lstat(abs)
		if err == nil && abs != a.document.Path() {
			a.choose("Заменить существующий файл?", []string{"Заменить", "Отмена"}, func(index int) {
				if index == 0 {
					write(abs)
				}
			})
			return
		}
		if err != nil && !os.IsNotExist(err) {
			a.message(err.Error())
			return
		}
		write(abs)
	})
}

func (a *AppContext) Lint() {
	calllog.Call("AppContext.Lint()")

	if err := a.runLint(); err != nil {
		a.message(err.Error())
		return
	}
	diagnostics := a.document.Diagnostics()
	if len(diagnostics) == 0 {
		a.currentError = -1
		a.syncDiagnostics()
		a.message("Ошибок не найдено")
		return
	}
	a.currentError = 0
	a.syncDiagnostics()
	a.focusError(0)
}

func (a *AppContext) NextError() { a.moveError(1) }
func (a *AppContext) PrevError() { a.moveError(-1) }

func (a *AppContext) moveError(dir int) {
	diagnostics := a.document.Diagnostics()
	if len(diagnostics) == 0 {
		return
	}
	i := a.currentError
	if i < 0 {
		i = 0
	}
	for range diagnostics {
		i = (i + dir + len(diagnostics)) % len(diagnostics)
		if !diagnostics[i].Skipped {
			a.currentError = i
			a.focusError(i)
			return
		}
	}
}

func (a *AppContext) focusError(i int) {
	diagnostics := a.document.Diagnostics()
	if i < 0 || i >= len(diagnostics) {
		return
	}
	a.renderer.HighlightError(i, diagnostics[i].Start, diagnostics[i].End)
}

func (a *AppContext) FixError() {
	calllog.Call("AppContext.FixError()")

	diagnostics := a.document.Diagnostics()
	if len(diagnostics) == 0 {
		return
	}
	pos := a.renderer.CursorPos()
	for i, d := range diagnostics {
		if pos >= d.Start && pos <= d.End {
			a.SelectError(i)
			return
		}
	}
	if a.currentError >= 0 && a.currentError < len(diagnostics) {
		a.SelectError(a.currentError)
	}
}

func (a *AppContext) SelectError(index int) {
	diagnostics := a.document.Diagnostics()
	if index < 0 || index >= len(diagnostics) {
		return
	}
	a.currentError = index
	a.focusError(index)
	d := diagnostics[index]
	suggestions := a.suggestions(index)
	a.chooseFix(d.Word, suggestions, func(choice int) {
		switch {
		case choice >= 0 && choice < len(suggestions):
			a.applyFix(index, suggestions[choice])
		case choice == len(suggestions):
			a.skipError(index)
		}
	})
}

func (a *AppContext) applyFix(index int, replacement string) {
	var fixPos int
	if diagnostics := a.document.Diagnostics(); index >= 0 && index < len(diagnostics) {
		fixPos = diagnostics[index].Start
	}
	if err := a.document.ApplyFix(index, replacement); err != nil {
		a.message(err.Error())
		return
	}
	a.suggCache = nil
	a.currentError = -1
	err := a.runLint()
	a.refresh(true)
	a.schedulePreview(previewDebounceDelay)
	if err != nil {
		a.message(err.Error())
		a.syncDiagnostics()
		return
	}
	diagnostics := a.document.Diagnostics()
	a.syncDiagnostics()
	if len(diagnostics) == 0 {
		a.currentError = -1
		a.message("Ошибок не найдено")
		return
	}

	target, dist := -1, 0
	for i, d := range diagnostics {
		dd := d.Start - fixPos
		if dd < 0 {
			dd = -dd
		}
		if target < 0 || dd < dist {
			target, dist = i, dd
		}
	}
	a.currentError = target
	a.focusError(target)
}

func (a *AppContext) skipError(index int) {
	a.document.SkipError(index)
	a.syncDiagnostics()
	a.moveError(1)
}
