package editor

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/lint"
)

type fakeLinter struct {
	result lint.Result
	seen   string
	opts   lint.Options
	calls  int
}

func (f *fakeLinter) Check(plainText string, opts lint.Options) lint.Result {
	f.seen, f.opts = plainText, opts
	f.calls++
	return f.result
}

type fakeSuggester struct {
	*fakeLinter
	suggestions []string
	calls       int
	word        string
	max         int
}

func (f *fakeSuggester) Suggest(word string, max int) []string {
	f.calls++
	f.word, f.max = word, max
	return f.suggestions
}

func TestAppLintMapsPositionsAndOwnsResult(t *testing.T) {
	fake := &fakeLinter{result: lint.Result{Success: true, Errors: []lint.Error{
		{Start: len("Я "), End: len("Я програму"), Word: "програму", Message: "опечатка", Suggestions: []string{"программа"}},
	}}}
	a := NewAppContext(NewFileSystemAPI(), NewRenderer(), fake, nil)
	a.SetText("Я *програму*.")
	a.lintOpts = lint.Options{Language: "ru", MaxSuggestions: 3}
	if err := a.runLint(); err != nil {
		t.Fatal(err)
	}
	got := a.document.Diagnostics()
	if len(got) != 1 || a.document.Text()[got[0].Start:got[0].End] != "програму" || got[0].Message != "опечатка" || got[0].Skipped {
		t.Fatalf("incorrect diagnostics: %+v", got)
	}
	if fake.seen != "Я програму." || fake.opts != a.lintOpts {
		t.Fatalf("incorrect request: %q, %+v", fake.seen, fake.opts)
	}
	if fake.result.Errors[0].Start != len("Я ") {
		t.Fatal("source result mutated")
	}
	fake.result.Errors[0].Suggestions[0] = "changed"
	if a.document.Diagnostics()[0].Suggestions[0] != "программа" {
		t.Fatal("document aliases linter result")
	}
}

func TestAppLintPassesPlainTextWithoutMarkup(t *testing.T) {
	fake := &fakeLinter{result: lint.Result{Success: true}}
	a := NewAppContext(NewFileSystemAPI(), NewRenderer(), fake, nil)
	a.SetText("#set text(lang: \"ru\")\nСлово $x^2$ ещё.")
	if err := a.runLint(); err != nil {
		t.Fatal(err)
	}
	for _, drop := range []string{"set", "lang", "x^2"} {
		if strings.Contains(fake.seen, drop) {
			t.Fatalf("markup leaked to linter: %q", fake.seen)
		}
	}
	if !strings.Contains(fake.seen, "Слово") || !strings.Contains(fake.seen, "ещё") {
		t.Fatalf("plain text lost: %q", fake.seen)
	}
}

func TestAppLintFailurePreservesDiagnostics(t *testing.T) {
	for _, linter := range []lint.Linter{nil, &fakeLinter{result: lint.Result{ErrorMessage: "сбой"}}} {
		a := NewAppContext(NewFileSystemAPI(), NewRenderer(), linter, nil)
		a.SetText("текст")
		before := []Diagnostic{{Start: 0, End: len("текст"), Word: "текст", Skipped: true}}
		a.document.SetDiagnostics(before)
		a.suggCache = map[string][]string{"текст": {"тест"}}
		if err := a.runLint(); err == nil {
			t.Fatal("failure not reported")
		}
		if !reflect.DeepEqual(a.document.Diagnostics(), before) || a.document.Text() != "текст" || len(a.suggCache) != 1 {
			t.Fatal("failed check changed document or cache")
		}
	}
}

func TestAppLintSuccessClearsOldState(t *testing.T) {
	a := NewAppContext(NewFileSystemAPI(), NewRenderer(), &fakeLinter{result: lint.Result{Success: true}}, nil)
	a.document.SetDiagnostics([]Diagnostic{{Word: "old", Skipped: true}})
	a.suggCache = map[string][]string{"old": {"older"}}
	if err := a.runLint(); err != nil {
		t.Fatal(err)
	}
	if len(a.document.Diagnostics()) != 0 || len(a.suggCache) != 0 {
		t.Fatal("successful check retained old state")
	}
}

func TestAppSuggestionsAreLazyAndCached(t *testing.T) {
	for _, suggestions := range [][]string{{"программа"}, nil} {
		fake := &fakeSuggester{fakeLinter: &fakeLinter{result: lint.Result{Success: true, Errors: []lint.Error{
			{Start: 0, End: len("програму"), Word: "програму"},
			{Start: len("програму "), End: len("програму програму"), Word: "програму"},
		}}}, suggestions: suggestions}
		a := NewAppContext(NewFileSystemAPI(), NewRenderer(), fake, nil)
		a.SetText("програму програму")
		a.lintOpts.MaxSuggestions = 2
		if err := a.runLint(); err != nil {
			t.Fatal(err)
		}
		if fake.calls != 0 || a.document.Diagnostics()[0].Suggestions != nil {
			t.Fatal("suggestions computed eagerly")
		}
		for _, i := range []int{0, 0, 1} {
			got := a.suggestions(i)
			if !reflect.DeepEqual(got, suggestions) {
				t.Fatalf("suggestions: %v", got)
			}
			if len(got) > 0 {
				got[0] = "changed"
			}
		}
		if fake.calls != 1 || fake.word != "програму" || fake.max != 2 {
			t.Fatalf("unexpected suggestion calls: %+v", fake)
		}
		if !reflect.DeepEqual(a.document.Diagnostics()[1].Suggestions, suggestions) {
			t.Fatal("suggestions not stored in document")
		}
		if err := a.runLint(); err != nil {
			t.Fatal(err)
		}
		a.suggestions(0)
		if fake.calls != 2 {
			t.Fatal("new check kept old cache")
		}
	}
}

func TestAppSuggestionsReadyMissingAndInvalid(t *testing.T) {
	fake := &fakeSuggester{fakeLinter: &fakeLinter{}}
	a := NewAppContext(NewFileSystemAPI(), NewRenderer(), fake, nil)
	a.document.SetDiagnostics([]Diagnostic{{Word: "word", Suggestions: []string{"ready"}}})
	if got := a.suggestions(0); len(got) != 1 || got[0] != "ready" || fake.calls != 0 {
		t.Fatal("ready suggestions not used")
	}
	if a.suggestions(-1) != nil || a.suggestions(1) != nil || fake.calls != 0 {
		t.Fatal("invalid index requested suggestions")
	}
	a.linter = &fakeLinter{}
	a.document.SetDiagnostics([]Diagnostic{{Word: "word"}})
	if a.suggestions(0) != nil {
		t.Fatal("unexpected suggestions without Suggester")
	}
}

func TestAppCacheResetOnDocumentChanges(t *testing.T) {
	path := filepath.Join(t.TempDir(), "document.typ")
	if err := os.WriteFile(path, []byte("новый текст"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		change func(*AppContext)
	}{
		{"edit", func(a *AppContext) { a.SetText("текст") }},
		{"new", func(a *AppContext) { a.New() }},
		{"open", func(a *AppContext) { a.OpenInitial(path) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeLinter{}
			a := NewAppContext(NewFileSystemAPI(), NewRenderer(), fake, nil)
			a.suggCache = map[string][]string{"old": {"older"}}
			a.document.SetDiagnostics([]Diagnostic{{Word: "old"}})
			a.currentError = 0
			a.syncDiagnostics()
			tc.change(a)
			if len(a.suggCache) != 0 || len(a.document.Diagnostics()) != 0 || a.renderer.errCount != 0 || a.currentError != -1 {
				t.Fatal("document change kept old lint state")
			}
			if fake.calls != 0 {
				t.Fatal("document change triggered automatic lint")
			}
		})
	}
	a := NewAppContext(NewFileSystemAPI(), NewRenderer(), nil, nil)
	a.suggCache = map[string][]string{"old": {"older"}}
	a.OpenInitial(path + ".missing")
	if len(a.suggCache) != 1 {
		t.Fatal("failed open cleared cache")
	}
}

func TestAppFixRechecksAndFocusesRemainingError(t *testing.T) {
	fake := &fakeLinter{result: lint.Result{Success: true, Errors: []lint.Error{{Start: len("программа "), End: len("программа ашипка"), Word: "ашипка"}}}}
	a := NewAppContext(NewFileSystemAPI(), NewRenderer(), fake, nil)
	a.SetText("програму ашипка")
	a.document.SetDiagnostics([]Diagnostic{{Start: 0, End: len("програму"), Word: "програму"}})
	a.suggCache = map[string][]string{"програму": {"программа"}}
	a.applyFix(0, "программа")
	if fake.calls != 1 || fake.seen != "программа ашипка" || a.document.Text() != fake.seen {
		t.Fatal("fix did not recheck updated text")
	}
	if a.renderer.errCount != 1 || a.currentError != 0 || len(a.suggCache) != 0 {
		t.Fatal("fix did not refresh diagnostics or cache")
	}
	if selected, _, _ := a.renderer.area.GetSelection(); selected != "ашипка" {
		t.Fatalf("remaining error not selected: %q", selected)
	}
}

func TestTerminalFixFailureKeepsEditAndClearsDiagnostics(t *testing.T) {
	fake := &fakeLinter{result: lint.Result{ErrorMessage: "сбой"}}
	a, r, key := terminalWithLinter(t, fake)
	a.SetText("програму")
	a.document.SetDiagnostics([]Diagnostic{{Start: 0, End: len("програму"), Word: "програму"}})
	a.suggCache = map[string][]string{"програму": {"программа"}}
	a.applyFix(0, "программа")
	if fake.calls != 1 || a.document.Text() != "программа" || !a.dialog {
		t.Fatal("failed recheck lost edit or did not notify")
	}
	if len(a.document.Diagnostics()) != 0 || len(a.suggCache) != 0 || r.errCount != 0 || a.currentError != -1 {
		t.Fatal("failed recheck retained stale state")
	}
	key(tcell.KeyEscape, 0)
	key(tcell.KeyEnd, 0)
	key(tcell.KeyRune, '!')
	if a.document.Text() != "программа!" {
		t.Fatal("editing blocked after failure")
	}
}
