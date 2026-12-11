package editor

import (
	"testing"

	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/document"
)

func TestTextFormatterTrimsOnlyLineEndings(t *testing.T) {
	var formatter Formatter = TextFormatter{}
	cases := []struct {
		name, input, want string
	}{
		{"empty", "", ""},
		{"last line", "слово \t", "слово"},
		{"whitespace and blank lines", "  \t\n\n  текст\t \n", "\n\n  текст\n"},
		{"mixed line endings", "one  \r\ntwo\t\rthree \nlast\t", "one\r\ntwo\rthree\nlast"},
		{"interior characters", "  a\tb  c  \nhttps://a.b  \n3,14\t", "  a\tb  c\nhttps://a.b\n3,14"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc := document.New(nil)
			doc.SetText(tc.input)
			got, err := formatter.Format(doc)
			if err != nil || got != tc.want {
				t.Fatalf("Format(%q) = %q, %v; want %q", tc.input, got, err, tc.want)
			}
			doc.SetText(got)
			again, err := formatter.Format(doc)
			if err != nil || again != got {
				t.Fatalf("second Format(%q) = %q, %v", got, again, err)
			}
		})
	}
}
