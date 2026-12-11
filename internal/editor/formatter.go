package editor

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/rivo/tview"
	"github.com/rivo/uniseg"

	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/calllog"
	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/document"
)

// Formatter reads the document and returns a proposed replacement for its source.
// It must leave the document unchanged.
type Formatter interface {
	Format(doc *document.Document) (string, error)
}

// TextFormatter formats unambiguous plain text while preserving layout.
type TextFormatter struct{}

const sentencePunctuation = ".,!?;:"

type textColumn struct {
	width int
	next  rune
}

type textLine struct {
	text, ending string
	columns      map[int]textColumn
	tabbed       bool
}

func (TextFormatter) Format(doc *document.Document) (string, error) {
	calllog.Call("TextFormatter.Format(doc *document.Document)")

	text := doc.Text()
	var lines []textLine
	start := 0
	for i := 0; i < len(text); i++ {
		if text[i] != '\n' && text[i] != '\r' {
			continue
		}
		endingEnd := i + 1
		if text[i] == '\r' && endingEnd < len(text) && text[endingEnd] == '\n' {
			endingEnd++
		}
		lines = append(lines, textLine{text: text[start:i], ending: text[i:endingEnd]})
		start, i = endingEnd, endingEnd-1
	}
	lines = append(lines, textLine{text: text[start:]})
	for i := range lines {
		lines[i].columns, lines[i].tabbed = alignmentColumns(lines[i].text)
	}
	var formatted strings.Builder
	formatted.Grow(len(text))
	for i, line := range lines {
		aligned := (i > 0 && mayShareColumns(line, lines[i-1])) ||
			(i+1 < len(lines) && mayShareColumns(line, lines[i+1]))
		if aligned {
			formatted.WriteString(strings.TrimRight(line.text, " \t"))
		} else {
			formatted.WriteString(formatTextLine(line.text))
		}
		formatted.WriteString(line.ending)
	}
	return formatted.String(), nil
}

// alignmentColumns records where fields start, in terminal display columns.
func alignmentColumns(line string) (map[int]textColumn, bool) {
	input := []rune(strings.TrimRight(line, " \t"))
	columns := make(map[int]textColumn)
	column := 0
	contentSeen := false
	tabbed := false
	for i := 0; i < len(input); {
		if input[i] != ' ' && input[i] != '\t' {
			start := i
			for i < len(input) && input[i] != ' ' && input[i] != '\t' {
				i++
			}
			column += uniseg.StringWidth(string(input[start:i]))
			contentSeen = true
			continue
		}
		width := 0
		for i < len(input) && (input[i] == ' ' || input[i] == '\t') {
			if input[i] == '\t' {
				if contentSeen {
					tabbed = true
				}
				step := tview.TabSize
				column += step
				width += step
			} else {
				column++
				width++
			}
			i++
		}
		if contentSeen && i < len(input) {
			columns[column] = textColumn{width: width, next: input[i]}
		}
	}
	return columns, tabbed
}

func mayShareColumns(a, b textLine) bool {
	singleSpaceMatches := 0
	for column, field := range a.columns {
		if other, ok := b.columns[column]; ok {
			if unicode.IsPunct(field.next) || unicode.IsPunct(other.next) {
				if field.next == other.next || (field.width >= 2 && other.width >= 2) {
					return true
				}
			} else if field.width >= 2 || other.width >= 2 {
				return true
			} else {
				singleSpaceMatches++
				if singleSpaceMatches >= 2 {
					return true
				}
			}
		}
		if field.width >= 2 && b.tabbed {
			return true
		}
	}
	if a.tabbed {
		for _, field := range b.columns {
			if field.width >= 2 {
				return true
			}
		}
	}
	return false
}

// Dotted tokens can be URLs even without a scheme, so preserve them when their
// meaning is ambiguous with two sentences that have no intervening space.
var urlPattern = regexp.MustCompile(
	`(?i:\b(?:(?:[a-z][a-z0-9+.-]*:|www\.)[^\s<>"]+|[a-z0-9](?:[a-z0-9-]*[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]*[a-z0-9])?)+(?:[/:?#][^\s<>"]*)?))` +
		`|(?:[\pL\pN-]+\.)+[\pL\pN-]{2,}(?:[/:?#][^\s<>"]*)?`)

func formatTextLine(line string) string {
	input := []rune(strings.TrimRight(line, " \t"))
	indent := 0
	for indent < len(input) && (input[indent] == ' ' || input[indent] == '\t') {
		indent++
	}
	if !canFormatProse(input[indent:]) {
		return string(input)
	}
	protected := make([]bool, len(input))
	inputText := string(input)
	byteOffset, runeOffset := 0, 0
	for _, match := range urlPattern.FindAllStringIndex(inputText, -1) {
		runeOffset += utf8.RuneCountInString(inputText[byteOffset:match[0]])
		start := runeOffset
		runeOffset += utf8.RuneCountInString(inputText[match[0]:match[1]])
		if !isDecimalLiteral(inputText[match[0]:match[1]]) {
			for i := start; i < runeOffset; i++ {
				protected[i] = true
			}
		}
		byteOffset = match[1]
	}
	result := append([]rune(nil), input[:indent]...)
	for i := indent; i < len(input); i++ {
		ch := input[i]
		if protected[i] || isNumericPunctuation(input, i) {
			result = append(result, ch)
			continue
		}
		if strings.ContainsRune(sentencePunctuation, ch) {
			previous := i - 1
			for previous >= indent && input[previous] == ' ' {
				previous--
			}
			separatedURL := previous >= indent && previous < i-1 && protected[previous]
			if !separatedURL {
				for len(result) > indent && result[len(result)-1] == ' ' {
					result = result[:len(result)-1]
				}
			}
			result = append(result, ch)
			for i+1 < len(input) && input[i+1] == ' ' {
				i++
			}
			if i+1 < len(input) && !strings.ContainsRune(".,!?;:»”’)]}", input[i+1]) &&
				!(input[i+1] == '"' && ch != ':' && ch != ';') {
				result = append(result, ' ')
			}
		} else if ch == ' ' && i+2 < len(input) && input[i+1] == ' ' &&
			i > indent && isWordRune(input[i-1]) && isWordRune(input[i+2]) {
			result = append(result, ' ')
			i++
		} else {
			result = append(result, ch)
		}
	}
	return string(result)
}

// canFormatProse keeps tabs, wide gaps and short two-field rows intact.
func canFormatProse(line []rune) bool {
	wordGaps := 0
	for i := 0; i < len(line); i++ {
		if line[i] == '\t' {
			return false
		}
		if line[i] != ' ' {
			continue
		}
		start := i
		for i+1 < len(line) && line[i+1] == ' ' {
			i++
		}
		width := i - start + 1
		if width > 2 {
			return false
		}
		if width == 2 && start > 0 && i+1 < len(line) && isWordRune(line[i+1]) &&
			(isWordRune(line[start-1]) || strings.ContainsRune(sentencePunctuation, line[start-1])) {
			if unicode.IsDigit(line[start-1]) || unicode.IsDigit(line[i+1]) || unicode.IsUpper(line[i+1]) {
				return false
			}
			wordGaps++
		}
	}
	return wordGaps == 0 || (wordGaps == 1 && len(strings.Fields(string(line))) >= 3 &&
		len(line) > 0 && unicode.IsUpper(line[0]) && startsWithSentenceSubject(line) &&
		strings.ContainsRune(".!?", line[len(line)-1]))
}

func isWordRune(ch rune) bool {
	return unicode.IsLetter(ch) || unicode.IsDigit(ch)
}

func isNumericPunctuation(line []rune, i int) bool {
	if !strings.ContainsRune(".,:;", line[i]) {
		return false
	}
	if (line[i] == '.' || line[i] == ',') && i+1 < len(line) && unicode.IsDigit(line[i+1]) &&
		(i == 0 || !isWordRune(line[i-1])) {
		return true
	}
	left, right := i-1, i+1
	for left >= 0 && line[left] == ' ' {
		left--
	}
	for right < len(line) && line[right] == ' ' {
		right++
	}
	return left >= 0 && right < len(line) && unicode.IsDigit(line[left]) && unicode.IsDigit(line[right])
}

// A numeric domain-shaped match such as 2.75 is a number, not a URL.
func isDecimalLiteral(text string) bool {
	dots := 0
	for _, ch := range text {
		if ch == '.' {
			dots++
		} else if !unicode.IsDigit(ch) {
			return false
		}
	}
	return dots == 1
}

// A short list of sentence subjects makes isolated rows less likely to be
// mistaken for prose. Other ambiguous rows are left alone.
func startsWithSentenceSubject(line []rune) bool {
	fields := strings.Fields(string(line))
	if len(fields) == 0 {
		return false
	}
	first := strings.ToLower(strings.TrimRight(fields[0], sentencePunctuation))
	switch first {
	case "я", "ты", "он", "она", "оно", "мы", "вы", "они", "это",
		"i", "you", "he", "she", "it", "we", "they", "this", "that":
		return true
	default:
		return false
	}
}
