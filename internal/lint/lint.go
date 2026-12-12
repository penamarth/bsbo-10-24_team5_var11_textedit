package lint

import "github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/document"

type Options struct {
	Language string

	MaxSuggestions int
}

type Error struct {
	Start, End  int
	Word        string
	Message     string
	Suggestions []string
}

type Result struct {
	Errors       []Error
	Success      bool
	ErrorMessage string
}

type Linter interface {
	// Check returns byte offsets in the document source.
	Check(doc *document.Document, opts Options) Result
}

type Suggester interface {
	Suggest(word string, max int) []string
}

func checkDocument(doc *document.Document, misspelled func(string) bool) Result {
	plain := extractPlainText(doc.Text())
	text := plain.text
	var errs []Error
	eachWord(text, func(start, end int) {
		word := text[start:end]
		if !misspelled(word) {
			return
		}
		sourceStart, sourceEnd := plain.mapRange(start, end)
		errs = append(errs, Error{
			Start:   sourceStart,
			End:     sourceEnd,
			Word:    word,
			Message: "Возможная опечатка",
		})
	})
	return Result{Errors: errs, Success: true}
}
