package editor

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestTerminalFormatIdempotentAcrossInputs(t *testing.T) {
	a, r, key := terminal(t)
	random := rand.New(rand.NewSource(20261127))
	tokens := []string{"слово", "текст", "а", "10", "3,14", "https://x.test/a,b", ",", "!", ".", ":", " ", "  ", "   ", "\n", "\t", "»"}
	for n := 0; n < 1500; n++ {
		var text strings.Builder
		for count := random.Intn(15) + 1; count > 0; count-- {
			text.WriteString(tokens[random.Intn(len(tokens))])
		}
		before := text.String()
		r.area.SetText(before, false)
		key(tcell.KeyCtrlG, 0)
		once := a.document.Text()
		withoutSpaces := func(s string) string {
			return strings.NewReplacer(" ", "", "\t", "").Replace(s)
		}
		if withoutSpaces(before) != withoutSpaces(once) {
			t.Fatalf("input %q: changed non-space content to %q", before, once)
		}
		key(tcell.KeyCtrlG, 0)
		if twice := a.document.Text(); once != twice {
			t.Fatalf("input %q: first %q; second %q", before, once, twice)
		}
	}
}
