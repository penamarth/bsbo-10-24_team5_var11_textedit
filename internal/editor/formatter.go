package editor

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mattn/go-runewidth"
)

// Formatter transforms a document's source without changing the document.
type Formatter interface {
	Format(text string) (string, error)
}

// TextFormatter formats unambiguous plain text while preserving layout.
type TextFormatter struct{}

type textLine struct {
	text, ending string
	columns      map[int]int
	tabbed       bool
}

func (TextFormatter) Format(text string) (string, error) {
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
		aligned := (i > 0 && linesAligned(line, lines[i-1])) ||
			(i+1 < len(lines) && linesAligned(line, lines[i+1]))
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
func alignmentColumns(line string) (map[int]int, bool) {
	input := []rune(strings.TrimRight(line, " \t"))
	columns := make(map[int]int)
	column := 0
	contentSeen := false
	tabbed := false
	for i := 0; i < len(input); {
		if input[i] != ' ' && input[i] != '\t' {
			column += runewidth.RuneWidth(input[i])
			contentSeen = true
			i++
			continue
		}
		width := 0
		for i < len(input) && (input[i] == ' ' || input[i] == '\t') {
			if input[i] == '\t' {
				if contentSeen {
					tabbed = true
				}
				step := 8 - column%8
				column += step
				width += step
			} else {
				column++
				width++
			}
			i++
		}
		if contentSeen && i < len(input) {
			columns[column] = width
		}
	}
	return columns, tabbed
}

func linesAligned(a, b textLine) bool {
	for column, width := range a.columns {
		if otherWidth, ok := b.columns[column]; ok && (width >= 2 || otherWidth >= 2) {
			return true
		}
		if width >= 2 && b.tabbed {
			return true
		}
	}
	if a.tabbed {
		for _, width := range b.columns {
			if width >= 2 {
				return true
			}
		}
	}
	return false
}

var urlPattern = regexp.MustCompile(`(?i)\b(?:(?:[a-z][a-z0-9+.-]*://|mailto:|tel:|urn:|www\.)[^\s<>"']+|[a-z0-9](?:[a-z0-9-]*[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]*[a-z0-9])?)+(?:[/?#][^\s<>"']*)?)`)

func formatTextLine(line string) string {
	input := []rune(strings.TrimRight(line, " \t"))
	indent := 0
	for indent < len(input) && (input[indent] == ' ' || input[indent] == '\t') {
		indent++
	}
	if !isUnambiguousProse(input[indent:]) {
		return string(input)
	}
	protected := make([]bool, len(input))
	inputText := string(input)
	for _, match := range urlPattern.FindAllStringIndex(inputText, -1) {
		start := utf8.RuneCountInString(inputText[:match[0]])
		end := utf8.RuneCountInString(inputText[:match[1]])
		for i := start; i < end; i++ {
			protected[i] = true
		}
	}
	result := append([]rune(nil), input[:indent]...)
	for i := indent; i < len(input); i++ {
		ch := input[i]
		if protected[i] || isNumericPunctuation(input, i) {
			result = append(result, ch)
			continue
		}
		if strings.ContainsRune(".,!?;:", ch) {
			for len(result) > indent && result[len(result)-1] == ' ' {
				result = result[:len(result)-1]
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

// isUnambiguousProse keeps tabs, wide gaps and short two-field rows intact.
func isUnambiguousProse(line []rune) bool {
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
			(isWordRune(line[start-1]) || strings.ContainsRune(".,!?;:", line[start-1])) {
			if unicode.IsDigit(line[start-1]) || unicode.IsDigit(line[i+1]) || unicode.IsUpper(line[i+1]) {
				return false
			}
			wordGaps++
		}
	}
	return wordGaps == 0 || (wordGaps == 1 && len(strings.Fields(string(line))) >= 3 &&
		len(line) > 0 && strings.ContainsRune(".!?", line[len(line)-1]))
}

func isWordRune(ch rune) bool {
	return unicode.IsLetter(ch) || unicode.IsDigit(ch)
}

func isNumericPunctuation(line []rune, i int) bool {
	if !strings.ContainsRune(".,:;", line[i]) {
		return false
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
