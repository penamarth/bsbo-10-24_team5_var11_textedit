package lsp

import (
	"bytes"
	"encoding/json"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/calllog"
	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/document"
)

type Position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}
type Range struct {
	Start Position `json:"start"`
	End   Position `json:"end"`
}

func positionAt(text string, offset int) (p Position) {
	for i := 0; i < offset; {
		r, n := utf8.DecodeRuneInString(text[i:])
		i += n
		switch r {
		case '\r', '\n':
			if r == '\r' && i < offset && text[i] == '\n' {
				i++
			}
			p.Line++
			p.Character = 0
		default:
			p.Character += utf16.RuneLen(r)
		}
	}
	return
}

func lineStarts(text string) []int {
	starts := []int{0}
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '\r':
			if i+1 < len(text) && text[i+1] == '\n' {
				i++
			}
		case '\n':
		default:
			continue
		}
		starts = append(starts, i+1)
	}
	return starts
}

func (p Position) offset(text string, starts []int) (int, bool) {
	if p.Line < 0 || p.Line >= len(starts) || p.Character < 0 {
		return 0, false
	}
	i, units := starts[p.Line], 0
	for units < p.Character {
		if i == len(text) || text[i] == '\r' || text[i] == '\n' {
			return 0, false
		}
		r, n := utf8.DecodeRuneInString(text[i:])
		units += utf16.RuneLen(r)
		i += n
	}
	return i, units == p.Character
}

type edit struct {
	start, end int
	text       string
}

type Completion struct {
	Label  string
	edits  []edit // sorted, non-overlapping edits against the request snapshot
	cursor int    // byte offset after applying every edit
}

// Replacement combines the server's edits into one undoable TextArea edit.
func (c Completion) Replacement(snapshot *document.Document) (start, end int, text string, cursor int) {
	calllog.Call("Completion.Replacement(snapshot *document.Document)")

	source := snapshot.Text()
	start = c.edits[0].start
	end = start
	var b strings.Builder
	for _, e := range c.edits {
		b.WriteString(source[end:e.start])
		b.WriteString(e.text)
		end = e.end
	}
	return start, end, b.String(), c.cursor
}

type textEdit struct {
	Range   *Range
	NewText string
}

type item struct {
	Label               string
	InsertText          string
	InsertTextFormat    int
	TextEdit            *textEdit
	AdditionalTextEdits []textEdit
}

// Tinymist also sends numbered snippet placeholders to plain-text clients.
// Expand simple tab stops and defaults and place the cursor at the first stop.
// Omit unsupported syntax instead of inserting raw snippet markup.
var snippetToken = regexp.MustCompile(`^\$(?:([0-9]+)|\{([0-9]+)(?::([^{}$\\]*))?\})`)

func expandSnippet(text string) (string, int, bool) {
	var b strings.Builder
	best, cursor := 0, -1
	for len(text) > 0 {
		switch text[0] {
		case '$':
			m := snippetToken.FindStringSubmatch(text)
			if m == nil {
				return "", 0, false
			}
			n, err := strconv.Atoi(m[1] + m[2])
			if err != nil {
				return "", 0, false
			}
			if cursor < 0 || n > 0 && (best == 0 || n < best) {
				best, cursor = n, b.Len()
			}
			b.WriteString(m[3])
			text = text[len(m[0]):]
		case '\\':
			if len(text) > 1 && strings.ContainsRune(`\$}`, rune(text[1])) {
				text = text[1:]
			}
			b.WriteByte(text[0])
			text = text[1:]
		default:
			b.WriteByte(text[0])
			text = text[1:]
		}
	}
	if cursor < 0 {
		cursor = b.Len()
	}
	return b.String(), cursor, true
}

func (e textEdit) decode(source string, starts []int) (edit, bool) {
	if e.Range == nil {
		return edit{}, false
	}
	a, ok1 := e.Range.Start.offset(source, starts)
	b, ok2 := e.Range.End.offset(source, starts)
	return edit{a, b, e.NewText}, ok1 && ok2 && a <= b
}

func (it item) completion(source string, starts []int, prefix, pos int) (Completion, bool) {
	main := edit{prefix, pos, it.InsertText}
	if main.text == "" {
		main.text = it.Label
	}
	if it.TextEdit != nil {
		var ok bool
		main, ok = it.TextEdit.decode(source, starts)
		if !ok || main.start > pos || main.end < pos {
			return Completion{}, false
		}
	}
	caret := len(main.text)
	if it.InsertTextFormat == 2 {
		var ok bool
		main.text, caret, ok = expandSnippet(main.text)
		if !ok {
			return Completion{}, false
		}
	}
	c := Completion{Label: it.Label, cursor: main.start + caret, edits: []edit{main}}
	for _, extra := range it.AdditionalTextEdits {
		e, ok := extra.decode(source, starts)
		if !ok {
			return Completion{}, false
		}
		if e.end <= main.start {
			c.cursor += len(e.text) - (e.end - e.start)
		}
		c.edits = append(c.edits, e)
	}
	sort.SliceStable(c.edits, func(i, j int) bool { return c.edits[i].start < c.edits[j].start })
	for i := 1; i < len(c.edits); i++ {
		if c.edits[i].start < c.edits[i-1].end || c.edits[i].start == c.edits[i-1].start {
			return Completion{}, false
		}
	}
	return c, it.Label != ""
}

func completions(raw json.RawMessage, source string, pos int) ([]Completion, error) {
	var list struct{ Items []item }
	var err error
	if bytes.HasPrefix(bytes.TrimSpace(raw), []byte("[")) {
		err = json.Unmarshal(raw, &list.Items)
	} else {
		err = json.Unmarshal(raw, &list)
	}
	if err != nil {
		return nil, err
	}
	prefix := pos
	for prefix > 0 {
		r, n := utf8.DecodeLastRuneInString(source[:prefix])
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '-' {
			break
		}
		prefix -= n
	}
	starts := lineStarts(source)
	var result []Completion
	for _, it := range list.Items {
		if c, ok := it.completion(source, starts, prefix, pos); ok {
			result = append(result, c)
		}
	}
	return result, nil
}

func hoverText(raw json.RawMessage) string {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return ""
	}
	switch raw[0] {
	case '[':
		var parts []json.RawMessage
		if json.Unmarshal(raw, &parts) != nil {
			return ""
		}
		var lines []string
		for _, part := range parts {
			if line := hoverText(part); line != "" {
				lines = append(lines, line)
			}
		}
		return strings.Join(lines, "\n\n")
	case '"':
		var text string
		_ = json.Unmarshal(raw, &text)
		return text
	default:
		var markup struct{ Value string }
		_ = json.Unmarshal(raw, &markup)
		return markup.Value
	}
}
