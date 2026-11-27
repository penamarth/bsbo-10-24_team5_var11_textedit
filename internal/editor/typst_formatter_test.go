package editor

import "testing"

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
	got, err := formatter.Format(source)
	if err != nil || got != want {
		t.Fatalf("format: got %q, error %v; want %q", got, err, want)
	}
	again, err := formatter.Format(got)
	if err != nil || again != got {
		t.Fatalf("second format: got %q, error %v", again, err)
	}
}

func TestTypstFormatterKeepsConsistentCRLF(t *testing.T) {
	requireTypstyle(t)
	got, err := (TypstFormatter{}).Format("#let sum(a,b)=a+b\r\n\r\nText.\r\n")
	want := "#let sum(a, b) = a + b\r\n\r\nText.\r\n"
	if err != nil || got != want {
		t.Fatalf("format: got %q, error %v; want %q", got, err, want)
	}
}

func TestTypstFormatterMixedLineEndingsFollowTypstylePolicy(t *testing.T) {
	requireTypstyle(t)
	source := "#let sum(a,b)=a+b\r\n\nText.\r\nSecond.\n"
	want := "#let sum(a, b) = a + b\n\nText.\nSecond.\n"
	got, err := (TypstFormatter{}).Format(source)
	if err != nil || got != want {
		t.Fatalf("format: got %q, error %v; want %q", got, err, want)
	}
}
