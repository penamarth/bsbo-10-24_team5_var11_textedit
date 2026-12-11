package lint

import (
	"testing"

	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/document"
)

func documentWithText(text string) *document.Document {
	doc := document.New(nil)
	doc.SetText(text)
	return doc
}

func TestCheckReportsMisspellingsWithOffsets(t *testing.T) {
	l := NewTextLinter([]string{"программа"})
	source := "// лишняясстрока\r\nпрога *програму*"
	res := l.Check(documentWithText(source), Options{})
	if !res.Success || len(res.Errors) != 2 {
		t.Fatalf("expected 2 errors, got %+v", res)
	}
	first, second := res.Errors[0], res.Errors[1]
	if first.Word != "прога" || source[first.Start:first.End] != "прога" {
		t.Fatalf("first error: %+v", first)
	}
	wantStart := len("// лишняясстрока\r\nпрога *")
	if second.Word != "програму" || second.Start != wantStart || second.End != wantStart+len("програму") {
		t.Fatalf("second error: %+v", second)
	}
}

func TestCheckIgnoresKnownWords(t *testing.T) {
	l := NewTextLinter([]string{"колбаса"})
	for _, word := range []string{"колбаса", "Колбаса", "КОЛБАСА"} {
		res := l.Check(documentWithText(word), Options{})
		if len(res.Errors) != 0 {
			t.Fatalf("%q flagged: %+v", word, res.Errors)
		}
	}
}

func TestCheckSkipsNonLetters(t *testing.T) {
	l := NewTextLinter(nil)
	res := l.Check(documentWithText("123 ... --- !!"), Options{})
	if len(res.Errors) != 0 {
		t.Fatalf("numbers and punctuation flagged: %+v", res.Errors)
	}
}

func TestSuggestionsRankedByDistance(t *testing.T) {
	l := NewTextLinter([]string{"котлета", "кот", "колдун"})
	sugg := l.Suggest("котт", 0)
	if len(sugg) == 0 || sugg[0] != "кот" {
		t.Fatalf("suggestions: %v", sugg)
	}
}

func TestSuggestionsLimitedByOptions(t *testing.T) {
	l := NewTextLinter([]string{"кат", "кот", "кит", "котт", "кадр"})
	if len(l.Suggest("котр", 2)) > 2 {
		t.Fatal("limit ignored")
	}
}
