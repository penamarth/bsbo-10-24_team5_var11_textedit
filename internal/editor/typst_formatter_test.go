package editor

import (
	"testing"

	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/document"
)

func TestTypstFormatterPreservesMeaningfulWhitespaceAndImports(t *testing.T) {
	requireTypstyle(t)
	source := "#import \"b.typ\": zebra, alpha\n" +
		"#import \"a.typ\": zebra, beta\n\n" +
		"Первый абзац\nвторая строка\n\n" +
		"#let sum(a,b)=a+b\n\n" +
		"```txt\n  significant  \n  \t\n```\n\n" +
		"#let multi = \"first  \n  second  \n\"\n"
	want := "#import \"b.typ\": zebra, alpha\n" +
		"#import \"a.typ\": zebra, beta\n\n" +
		"Первый абзац\nвторая строка\n\n" +
		"#let sum(a, b) = a + b\n\n" +
		"```txt\n  significant  \n  \t\n```\n\n" +
		"#let multi = \"first  \n  second  \n\"\n"
	var formatter Formatter = TypstFormatter{}
	doc := document.New(nil)
	doc.SetText(source)
	got, err := formatter.Format(doc)
	if err != nil || got != want {
		t.Fatalf("format: got %q, error %v; want %q", got, err, want)
	}
	doc.SetText(got)
	again, err := formatter.Format(doc)
	if err != nil || again != got {
		t.Fatalf("second format: got %q, error %v", again, err)
	}
}

func TestTypstFormatterKeepsConsistentCRLF(t *testing.T) {
	requireTypstyle(t)
	doc := document.New(nil)
	doc.SetText("#let sum(a,b)=a+b\r\n\r\nText.\r\n")
	got, err := (TypstFormatter{}).Format(doc)
	want := "#let sum(a, b) = a + b\r\n\r\nText.\r\n"
	if err != nil || got != want {
		t.Fatalf("format: got %q, error %v; want %q", got, err, want)
	}
}

func TestTypstFormatterMixedLineEndingsFollowTypstylePolicy(t *testing.T) {
	requireTypstyle(t)
	source := "#let sum(a,b)=a+b\r\n\nText.\r\nSecond.\n"
	want := "#let sum(a, b) = a + b\n\nText.\nSecond.\n"
	doc := document.New(nil)
	doc.SetText(source)
	got, err := (TypstFormatter{}).Format(doc)
	if err != nil || got != want {
		t.Fatalf("format: got %q, error %v; want %q", got, err, want)
	}
}
