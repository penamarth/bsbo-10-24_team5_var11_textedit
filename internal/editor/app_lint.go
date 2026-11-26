package editor

import (
	"errors"
	"slices"
	"strings"

	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/lint"
)

// runLint applies only successful results, using the same source snapshot for
// checking and translating positions. It does not update the terminal UI.
func (a *AppContext) runLint() error {
	if a.linter == nil {
		return errors.New("средство проверки правописания недоступно")
	}
	plain := a.document.PlainText()
	res := a.linter.Check(plain.text, a.lintOpts)
	if !res.Success {
		return errors.New(res.ErrorMessage)
	}
	diagnostics := make([]Diagnostic, len(res.Errors))
	for i, e := range res.Errors {
		start, end := plain.mapRange(e.Start, e.End)
		diagnostics[i] = Diagnostic{
			Start: start, End: end, Word: e.Word,
			Message: e.Message, Suggestions: e.Suggestions,
		}
	}
	a.document.SetDiagnostics(diagnostics)
	a.suggCache = make(map[string][]string)
	return nil
}

func (a *AppContext) suggestions(index int) []string {
	diagnostics := a.document.Diagnostics()
	if index < 0 || index >= len(diagnostics) {
		return nil
	}
	e := diagnostics[index]
	if e.Suggestions != nil {
		return e.Suggestions
	}
	key := strings.ToLower(e.Word)
	if sugg, ok := a.suggCache[key]; ok {
		a.document.SetSuggestions(index, sugg)
		return slices.Clone(sugg)
	}
	s, ok := a.linter.(lint.Suggester)
	if !ok {
		return nil
	}
	sugg := s.Suggest(e.Word, a.lintOpts.MaxSuggestions)
	if a.suggCache == nil {
		a.suggCache = make(map[string][]string)
	}
	a.suggCache[key] = slices.Clone(sugg)
	a.document.SetSuggestions(index, sugg)
	return slices.Clone(sugg)
}
