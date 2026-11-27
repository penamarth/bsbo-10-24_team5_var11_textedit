package editor

import (
	"slices"
	"sort"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// lintArea is a TextArea that additionally colors every lint diagnostic red.
// tview supports only one selection, so marked ranges are converted to screen
// rows and columns by probing them with Select/GetCursor, which use the same
// wrapped-line coordinates as TextArea.Draw. Only marks in the viewport are
// probed; results are cached until the marks or the width change.
type lintArea struct {
	*tview.TextArea
	marks    [][2]int
	cells    map[int][4]int
	width    int
	selected [2]int
	probed   bool
}

// lintMarkColor is #e64c0c at ~75% intensity; terminals cannot render alpha.
var lintMarkColor = tcell.NewRGBColor(0xad, 0x39, 0x09)

var lintMarkStyle = func(s tcell.Style) tcell.Style {
	return s.Foreground(lintMarkColor)
}

func newLintArea() *lintArea {
	return &lintArea{TextArea: tview.NewTextArea()}
}

// setMarks replaces the marked byte ranges [start, end) of the text.
func (l *lintArea) setMarks(marks [][2]int) {
	l.marks = slices.Clone(marks)
	slices.SortFunc(l.marks, func(a, b [2]int) int { return a[0] - b[0] })
	l.cells = nil
}

func (l *lintArea) Draw(screen tcell.Screen) {
	l.TextArea.Draw(screen)
	if len(l.marks) == 0 {
		return
	}
	x, y, width, height := l.GetInnerRect()
	if l.cells == nil || l.width != width {
		l.cells, l.width = make(map[int][4]int), width
	}
	rowOff, colOff := l.GetOffset()
	defer l.restoreSelection()
	missing := false
	first := sort.Search(len(l.marks), func(i int) bool {
		c, ok := l.cell(i)
		missing = missing || !ok
		return c[2] >= rowOff
	})
	if missing {
		return
	}
	for i := first; i < len(l.marks); i++ {
		c, ok := l.cell(i)
		if !ok || c[0] >= rowOff+height {
			break
		}
		for row := max(c[0], rowOff); row <= c[2] && row < rowOff+height; row++ {
			from, to := 0, colOff+width
			if row == c[0] {
				from = c[1]
			}
			if row == c[2] {
				to = c[3]
			}
			sy := y + row - rowOff
			for col := from; col < to; {
				sx := x + col - colOff
				mainc, combc, style, w := screen.GetContent(sx, sy)
				if sx >= x && sx < x+width {
					screen.SetContent(sx, sy, mainc, combc, lintMarkStyle(style))
				}
				col += max(w, 1)
			}
		}
	}
}

func (l *lintArea) restoreSelection() {
	if l.probed {
		l.Select(l.selected[0], l.selected[1])
		l.probed = false
	}
}

// cell returns the wrapped-line position (fromRow, fromCol, toRow, toCol) of
// mark i. Probing is skipped while the user holds a selection other than a
// mark, because Select cannot restore a backward selection's direction.
func (l *lintArea) cell(i int) ([4]int, bool) {
	if c, ok := l.cells[i]; ok {
		return c, true
	}
	if !l.probed {
		_, start, end := l.GetSelection()
		if start != end && !slices.Contains(l.marks, [2]int{start, end}) {
			return [4]int{}, false
		}
		l.selected, l.probed = [2]int{start, end}, true
	}
	l.Select(l.marks[i][0], l.marks[i][1])
	fromRow, fromCol, toRow, toCol := l.GetCursor()
	c := [4]int{fromRow, fromCol, toRow, toCol}
	l.cells[i] = c
	return c, true
}
