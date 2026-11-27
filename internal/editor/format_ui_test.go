package editor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestTerminalFormatWholeDocumentAndUndo(t *testing.T) {
	path := filepath.Join(t.TempDir(), "document.txt")
	original := "first \t\r\n   second  \r\nlast"
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	a, r, key := terminal(t)
	a.OpenInitial(path)
	r.area.Select(len(a.document.Text()), len(a.document.Text()))
	typeText(key, " edit  ")
	key(tcell.KeyTab, 0)
	before := "first \t\r\n   second  \r\nlast edit  \t"
	if a.document.Text() != before {
		t.Fatalf("input: got %q, want %q", a.document.Text(), before)
	}
	r.area.Select(0, len("first"))
	key(tcell.KeyF11, 0)
	want := "first\r\n   second\r\nlast edit"
	if r.area.GetText() != want || a.document.Text() != want || !a.document.Modified() ||
		!strings.Contains(r.status.GetText(false), "несохранённые") {
		t.Fatalf("format: area=%q document=%q modified=%v", r.area.GetText(), a.document.Text(), a.document.Modified())
	}
	if disk, err := os.ReadFile(path); err != nil || string(disk) != original {
		t.Fatalf("format changed the file: %q, %v", disk, err)
	}
	key(tcell.KeyF11, 0)
	key(tcell.KeyCtrlZ, 0)
	if r.area.GetText() != before || a.document.Text() != before || !a.document.Modified() {
		t.Fatalf("undo: area=%q document=%q modified=%v", r.area.GetText(), a.document.Text(), a.document.Modified())
	}
	key(tcell.KeyCtrlY, 0)
	if a.document.Text() != want {
		t.Fatalf("redo: got %q, want %q", a.document.Text(), want)
	}
	key(tcell.KeyF2, 0)
	if disk, err := os.ReadFile(path); err != nil || string(disk) != "first\r\n   second\r\nlast edit" {
		t.Fatalf("save: %q, %v", disk, err)
	}
	if a.document.Modified() {
		t.Fatal("saved document is still marked modified")
	}
	if !strings.Contains(r.status.GetText(false), "Сохранён") {
		t.Fatal("saved status was not displayed")
	}
}

func TestTerminalFormatNewDocumentRestoresModifiedState(t *testing.T) {
	a, r, key := terminal(t)
	typeText(key, "  ")
	key(tcell.KeyF11, 0)
	if r.area.GetText() != "" || a.document.Modified() {
		t.Fatal("format should return the new document to its saved state")
	}
	key(tcell.KeyCtrlZ, 0)
	if r.area.GetText() != "  " || !a.document.Modified() {
		t.Fatal("undo should restore the unsaved text and modified state")
	}
}

func TestTerminalFormatNoChangePreservesRedo(t *testing.T) {
	a, _, key := terminal(t)
	key(tcell.KeyRune, 'x')
	key(tcell.KeyCtrlZ, 0)
	key(tcell.KeyF11, 0)
	key(tcell.KeyCtrlY, 0)
	if a.document.Text() != "x" {
		t.Fatal("formatting an unchanged document destroyed redo history")
	}
}

func TestTerminalFormatIsSeparateFromFollowingTyping(t *testing.T) {
	a, _, key := terminal(t)
	typeText(key, "x  ")
	key(tcell.KeyF11, 0)
	key(tcell.KeyRune, '!')
	key(tcell.KeyCtrlZ, 0)
	if a.document.Text() != "x" {
		t.Fatalf("undo typing: %q", a.document.Text())
	}
	key(tcell.KeyCtrlZ, 0)
	if a.document.Text() != "x  " {
		t.Fatalf("undo formatting: %q", a.document.Text())
	}
}

func TestTerminalFormatUnsupportedDocument(t *testing.T) {
	path := filepath.Join(t.TempDir(), "document.typ")
	if err := os.WriteFile(path, []byte("source  "), 0600); err != nil {
		t.Fatal(err)
	}
	a, r, key := terminal(t)
	a.OpenInitial(path)
	r.area.Select(len(a.document.Text()), len(a.document.Text()))
	key(tcell.KeyRune, '!')
	key(tcell.KeyF11, 0)
	if !a.dialog || a.document.Text() != "source  !" || !a.document.Modified() {
		t.Fatal("unsupported format did not leave the buffer intact and show a message")
	}
	key(tcell.KeyEscape, 0)
	key(tcell.KeyCtrlZ, 0)
	if a.document.Text() != "source  " || a.document.Modified() {
		t.Fatal("unsupported format changed the undo history")
	}
}

func TestTerminalFormatBlockedByDialog(t *testing.T) {
	a, r, key := terminal(t)
	typeText(key, "text  ")
	key(tcell.KeyF3, 0)
	_, dialog := r.pages.GetFrontPage()
	focus := r.app.GetFocus()
	key(tcell.KeyF11, 0)
	_, current := r.pages.GetFrontPage()
	if !a.dialog || current != dialog || r.app.GetFocus() != focus || a.document.Text() != "text  " {
		t.Fatal("format command interfered with the active dialog")
	}
	key(tcell.KeyEscape, 0)
	key(tcell.KeyF11, 0)
	if a.document.Text() != "text" {
		t.Fatal("format command did not work after closing the dialog")
	}
}

func TestTerminalFormatPreservesMixedLineEndingsOnSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mixed.txt")
	if err := os.WriteFile(path, []byte("a  \r\nb  \nc  "), 0600); err != nil {
		t.Fatal(err)
	}
	a, _, key := terminal(t)
	a.OpenInitial(path)
	key(tcell.KeyF11, 0)
	key(tcell.KeyF2, 0)
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if want := "a\r\nb\nc"; string(got) != want {
		t.Fatalf("saved line endings: got %q, want %q", got, want)
	}
}

func TestTerminalFormatPreservesPastedLineEndingsAndUndo(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mixed.txt")
	original := "\ufeffa  \r\nb  "
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	a, r, key := terminal(t)
	a.OpenInitial(path)
	r.area.Select(len(a.document.Text()), len(a.document.Text()))
	r.area.SetClipboard(nil, func() string { return "\nc\t" })
	key(tcell.KeyCtrlV, 0)
	before := "a  \r\nb  \nc\t"
	if got := a.document.Text(); got != before {
		t.Fatalf("paste: got %q, want %q", got, before)
	}
	key(tcell.KeyF11, 0)
	want := "a\r\nb\nc"
	if got := a.document.Text(); got != want {
		t.Fatalf("format: got %q, want %q", got, want)
	}
	if disk, err := os.ReadFile(path); err != nil || string(disk) != original {
		t.Fatalf("format changed the file: %q, %v", disk, err)
	}
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != before || !a.document.Modified() {
		t.Fatalf("undo: got %q, modified=%v", got, a.document.Modified())
	}
	key(tcell.KeyCtrlY, 0)
	key(tcell.KeyF2, 0)
	if disk, err := os.ReadFile(path); err != nil || string(disk) != "\ufeff"+want {
		t.Fatalf("save: %q, %v", disk, err)
	}
	if a.document.Modified() {
		t.Fatal("saved document is still marked modified")
	}
}

func TestTerminalCRLFNewlineIsUndoable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "crlf.txt")
	if err := os.WriteFile(path, []byte("one\r\ntwo"), 0600); err != nil {
		t.Fatal(err)
	}
	a, r, key := terminal(t)
	a.OpenInitial(path)
	r.area.Select(len("one"), len("one"))
	key(tcell.KeyEnter, 0)
	if got := a.document.Text(); got != "one\r\n\r\ntwo" {
		t.Fatalf("insert newline: %q", got)
	}
	key(tcell.KeyRune, 'X')
	if got := a.document.Text(); got != "one\r\nX\r\ntwo" {
		t.Fatalf("typing after newline: %q", got)
	}
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != "one\r\n\r\ntwo" {
		t.Fatalf("undo typing: %q", got)
	}
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != "one\r\ntwo" || a.document.Modified() {
		t.Fatalf("undo newline: %q, modified=%v", got, a.document.Modified())
	}
	key(tcell.KeyCtrlY, 0)
	key(tcell.KeyCtrlY, 0)
	key(tcell.KeyF2, 0)
	if disk, err := os.ReadFile(path); err != nil || string(disk) != "one\r\nX\r\ntwo" {
		t.Fatalf("save: %q, %v", disk, err)
	}
}

func TestTerminalFormatPlainTextInNewDocument(t *testing.T) {
	a, r, key := terminal(t)
	before := "Привет  ,мир !"
	typeText(key, before)
	key(tcell.KeyF11, 0)
	if got := r.area.GetText(); got != "Привет, мир!" {
		t.Fatalf("formatted text: got %q", got)
	}
	key(tcell.KeyF11, 0)
	if got := r.area.GetText(); got != "Привет, мир!" {
		t.Fatalf("second format: got %q", got)
	}
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != before || !a.document.Modified() {
		t.Fatalf("undo: got %q, modified=%v", got, a.document.Modified())
	}
}

func TestTerminalFormatPlainProseInFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "prose.txt")
	before := "  Это  обычная фраза.\r\n\nследующая строка\t "
	if err := os.WriteFile(path, []byte(before), 0600); err != nil {
		t.Fatal(err)
	}
	a, r, key := terminal(t)
	a.OpenInitial(path)
	key(tcell.KeyF11, 0)
	want := "  Это обычная фраза.\r\n\nследующая строка"
	if got := r.area.GetText(); got != want {
		t.Fatalf("formatted text: got %q, want %q", got, want)
	}
	key(tcell.KeyF11, 0)
	if got := r.area.GetText(); got != want {
		t.Fatalf("second format: got %q", got)
	}
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != before || a.document.Modified() {
		t.Fatalf("undo: got %q, modified=%v", got, a.document.Modified())
	}
	if disk, err := os.ReadFile(path); err != nil || string(disk) != before {
		t.Fatalf("format changed the file: %q, %v", disk, err)
	}
}

func TestTerminalFormatPreservesNumbersAndURLs(t *testing.T) {
	a, r, key := terminal(t)
	before := "  Цена 3,14 ,ссылка https://typst.app/a,b?x=1.2&y=3,4 !  "
	typeText(key, before)
	key(tcell.KeyF11, 0)
	want := "  Цена 3,14, ссылка https://typst.app/a,b?x=1.2&y=3,4 !"
	if got := r.area.GetText(); got != want {
		t.Fatalf("formatted text: got %q, want %q", got, want)
	}
	key(tcell.KeyF11, 0)
	if got := r.area.GetText(); got != want {
		t.Fatalf("second format: got %q", got)
	}
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != before {
		t.Fatalf("undo: got %q", got)
	}
}

func TestTerminalFormatPreservesAlignedAndAmbiguousRows(t *testing.T) {
	path := filepath.Join(t.TempDir(), "columns.txt")
	before := "Имя Фамилия  Город  \nИван Петров  Москва \r\nA\t, B\tC \rИмя  Возраст  \n\nЭто  обычная фраза здесь.  "
	if err := os.WriteFile(path, []byte(before), 0600); err != nil {
		t.Fatal(err)
	}
	a, r, key := terminal(t)
	a.OpenInitial(path)
	key(tcell.KeyF11, 0)
	want := "Имя Фамилия  Город\nИван Петров  Москва\r\nA\t, B\tC\rИмя  Возраст\n\nЭто обычная фраза здесь."
	if got := r.area.GetText(); got != want {
		t.Fatalf("formatted text: got %q, want %q", got, want)
	}
	key(tcell.KeyF11, 0)
	if got := r.area.GetText(); got != want {
		t.Fatalf("second format: got %q", got)
	}
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != before || a.document.Modified() {
		t.Fatalf("undo: got %q, modified=%v", got, a.document.Modified())
	}
}

func TestTerminalFormatCommonPunctuation(t *testing.T) {
	a, r, key := terminal(t)
	before := "Привет ,мир. Как дела?Хорошо ;спасибо :пока !"
	typeText(key, before)
	key(tcell.KeyF11, 0)
	want := "Привет, мир. Как дела? Хорошо; спасибо: пока!"
	if got := r.area.GetText(); got != want {
		t.Fatalf("formatted text: got %q, want %q", got, want)
	}
	key(tcell.KeyF11, 0)
	if got := r.area.GetText(); got != want {
		t.Fatalf("second format: got %q", got)
	}
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != before {
		t.Fatalf("undo: got %q", got)
	}
}

func TestTerminalFormatPunctuationWithQuotesAndBrackets(t *testing.T) {
	a, r, key := terminal(t)
	before := "Она сказала:«Привет ,мир!» (Да ! )"
	typeText(key, before)
	key(tcell.KeyF11, 0)
	want := "Она сказала: «Привет, мир!» (Да!)"
	if got := r.area.GetText(); got != want {
		t.Fatalf("formatted text: got %q, want %q", got, want)
	}
	key(tcell.KeyF11, 0)
	if got := r.area.GetText(); got != want {
		t.Fatalf("second format: got %q", got)
	}
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != before {
		t.Fatalf("undo: got %q", got)
	}
}

func TestTerminalFormatKeepsAmbiguousPunctuationColumnsAndNumbers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mixed.txt")
	before := "Имя:  Город  \n\nсумма 3 ,14 и 2.75 ,готово!  "
	if err := os.WriteFile(path, []byte(before), 0600); err != nil {
		t.Fatal(err)
	}
	a, r, key := terminal(t)
	a.OpenInitial(path)
	key(tcell.KeyF11, 0)
	want := "Имя:  Город\n\nсумма 3 ,14 и 2.75, готово!"
	if got := r.area.GetText(); got != want {
		t.Fatalf("formatted text: got %q, want %q", got, want)
	}
	key(tcell.KeyF11, 0)
	if got := r.area.GetText(); got != want {
		t.Fatalf("second format: got %q", got)
	}
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != before || a.document.Modified() {
		t.Fatalf("undo: got %q, modified=%v", got, a.document.Modified())
	}
}

func TestTerminalFormatPreservesOtherLinkForms(t *testing.T) {
	a, r, key := terminal(t)
	before := "Адрес mailto:team@example.com ,сайт example.com/path?a=1,2 !"
	typeText(key, before)
	key(tcell.KeyF11, 0)
	want := "Адрес mailto:team@example.com , сайт example.com/path?a=1,2 !"
	if got := r.area.GetText(); got != want {
		t.Fatalf("formatted text: got %q, want %q", got, want)
	}
	key(tcell.KeyF11, 0)
	if got := r.area.GetText(); got != want {
		t.Fatalf("second format: got %q", got)
	}
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != before {
		t.Fatalf("undo: got %q", got)
	}
}

func TestTerminalFormatPreservesSingleColumnHeader(t *testing.T) {
	path := filepath.Join(t.TempDir(), "header.txt")
	before := "Имя Фамилия  Город  \n\nЭто  обычная фраза.  "
	if err := os.WriteFile(path, []byte(before), 0600); err != nil {
		t.Fatal(err)
	}
	a, r, key := terminal(t)
	a.OpenInitial(path)
	key(tcell.KeyF11, 0)
	want := "Имя Фамилия  Город\n\nЭто обычная фраза."
	if got := r.area.GetText(); got != want {
		t.Fatalf("formatted text: got %q, want %q", got, want)
	}
	key(tcell.KeyF11, 0)
	if got := r.area.GetText(); got != want {
		t.Fatalf("second format: got %q", got)
	}
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != before || a.document.Modified() {
		t.Fatalf("undo: got %q, modified=%v", got, a.document.Modified())
	}
}

func TestTerminalFormatKeepsUnpunctuatedAmbiguousRow(t *testing.T) {
	path := filepath.Join(t.TempDir(), "single-row.txt")
	before := "имя фамилия  город  \n\nЭто  обычная фраза.  "
	if err := os.WriteFile(path, []byte(before), 0600); err != nil {
		t.Fatal(err)
	}
	a, r, key := terminal(t)
	a.OpenInitial(path)
	key(tcell.KeyF11, 0)
	want := "имя фамилия  город\n\nЭто обычная фраза."
	if got := r.area.GetText(); got != want {
		t.Fatalf("formatted text: got %q, want %q", got, want)
	}
	key(tcell.KeyF11, 0)
	if got := r.area.GetText(); got != want {
		t.Fatalf("second format: got %q", got)
	}
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != before || a.document.Modified() {
		t.Fatalf("undo: got %q, modified=%v", got, a.document.Modified())
	}
}

func TestTerminalFormatPreservesURLWithApostrophe(t *testing.T) {
	a, r, key := terminal(t)
	before := "Адрес https://example.com/a'b?x=1,2 ,дальше!"
	typeText(key, before)
	key(tcell.KeyF11, 0)
	want := "Адрес https://example.com/a'b?x=1,2 , дальше!"
	if got := r.area.GetText(); got != want {
		t.Fatalf("formatted text: got %q, want %q", got, want)
	}
	key(tcell.KeyF11, 0)
	if got := r.area.GetText(); got != want {
		t.Fatalf("second format: got %q", got)
	}
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != before {
		t.Fatalf("undo: got %q", got)
	}
}

func TestTerminalFormatPreservesLeadingDecimalSeparator(t *testing.T) {
	a, r, key := terminal(t)
	before := "Цена .5 ,да!"
	typeText(key, before)
	key(tcell.KeyF11, 0)
	want := "Цена .5, да!"
	if got := r.area.GetText(); got != want {
		t.Fatalf("formatted text: got %q, want %q", got, want)
	}
	key(tcell.KeyF11, 0)
	if got := r.area.GetText(); got != want {
		t.Fatalf("second format: got %q", got)
	}
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != before {
		t.Fatalf("undo: got %q", got)
	}
}

func TestTerminalFormatPreservesInternationalizedLink(t *testing.T) {
	a, r, key := terminal(t)
	before := "Сайт пример.рф/путь?цена=3,14 ,дальше!"
	typeText(key, before)
	key(tcell.KeyF11, 0)
	want := "Сайт пример.рф/путь?цена=3,14 , дальше!"
	if got := r.area.GetText(); got != want {
		t.Fatalf("formatted text: got %q, want %q", got, want)
	}
	key(tcell.KeyF11, 0)
	if got := r.area.GetText(); got != want {
		t.Fatalf("second format: got %q", got)
	}
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != before {
		t.Fatalf("undo: got %q", got)
	}
}

func TestTerminalFormatKeepsURLBoundaryBeforePunctuation(t *testing.T) {
	a, r, key := terminal(t)
	before := "Текст ,ссылка https://example.com/path !"
	typeText(key, before)
	key(tcell.KeyF11, 0)
	want := "Текст, ссылка https://example.com/path !"
	if got := r.area.GetText(); got != want {
		t.Fatalf("formatted text: got %q, want %q", got, want)
	}
	key(tcell.KeyF11, 0)
	if got := r.area.GetText(); got != want {
		t.Fatalf("second format: got %q", got)
	}
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != before {
		t.Fatalf("undo: got %q", got)
	}
}

func TestTerminalFormatPreservesVisuallyAlignedColumns(t *testing.T) {
	cases := []struct{ name, before, want string }{
		{"single spaces", "градус :значение  \nпогода :хорошая  ", "градус :значение\nпогода :хорошая"},
		{"emoji grapheme", "👩‍💻  текст слова.  \nXX  текст слова.  ", "👩‍💻  текст слова.\nXX  текст слова."},
		{"indentation tabs", "\tXX  текст слова.  \n    YY  текст слова.  ", "\tXX  текст слова.\n    YY  текст слова."},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "columns.txt")
			if err := os.WriteFile(path, []byte(tc.before), 0600); err != nil {
				t.Fatal(err)
			}
			a, r, key := terminal(t)
			a.OpenInitial(path)
			key(tcell.KeyF11, 0)
			if got := r.area.GetText(); got != tc.want {
				t.Fatalf("formatted text: got %q, want %q", got, tc.want)
			}
			key(tcell.KeyF11, 0)
			if got := r.area.GetText(); got != tc.want {
				t.Fatalf("second format: got %q", got)
			}
			key(tcell.KeyCtrlZ, 0)
			if got := a.document.Text(); got != tc.before || a.document.Modified() {
				t.Fatalf("undo: got %q, modified=%v", got, a.document.Modified())
			}
		})
	}
}

func TestTerminalFormatProseBesideAnotherLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "prose.txt")
	before := "Привет  ,мир !\nСлишком хорошо"
	if err := os.WriteFile(path, []byte(before), 0600); err != nil {
		t.Fatal(err)
	}
	a, r, key := terminal(t)
	a.OpenInitial(path)
	key(tcell.KeyF11, 0)
	want := "Привет, мир!\nСлишком хорошо"
	if got := r.area.GetText(); got != want {
		t.Fatalf("formatted text: got %q, want %q", got, want)
	}
	key(tcell.KeyF11, 0)
	if got := r.area.GetText(); got != want {
		t.Fatalf("second format: got %q", got)
	}
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != before || a.document.Modified() {
		t.Fatalf("undo: got %q, modified=%v", got, a.document.Modified())
	}
}

func TestTerminalFormatKeepsAmbiguousLowercaseRow(t *testing.T) {
	path := filepath.Join(t.TempDir(), "single-row.txt")
	before := "проект  исходный статус.  \n\nЭто  обычная фраза.  "
	if err := os.WriteFile(path, []byte(before), 0600); err != nil {
		t.Fatal(err)
	}
	a, r, key := terminal(t)
	a.OpenInitial(path)
	key(tcell.KeyF11, 0)
	want := "проект  исходный статус.\n\nЭто обычная фраза."
	if got := r.area.GetText(); got != want {
		t.Fatalf("formatted text: got %q, want %q", got, want)
	}
	key(tcell.KeyF11, 0)
	if got := r.area.GetText(); got != want {
		t.Fatalf("second format: got %q", got)
	}
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != before || a.document.Modified() {
		t.Fatalf("undo: got %q, modified=%v", got, a.document.Modified())
	}
}

func TestTerminalFormatPreservesInternationalDomainCase(t *testing.T) {
	a, r, key := terminal(t)
	before := "Сайты пример.Рф/путь?x=1,2 и пример.Рф ,готово!"
	typeText(key, before)
	key(tcell.KeyF11, 0)
	want := "Сайты пример.Рф/путь?x=1,2 и пример.Рф , готово!"
	if got := r.area.GetText(); got != want {
		t.Fatalf("formatted text: got %q, want %q", got, want)
	}
	key(tcell.KeyF11, 0)
	if got := r.area.GetText(); got != want {
		t.Fatalf("second format: got %q", got)
	}
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != before {
		t.Fatalf("undo: got %q", got)
	}
}

func TestTerminalFormatPreservesColumnsWithDashField(t *testing.T) {
	path := filepath.Join(t.TempDir(), "columns.txt")
	before := "Яблоко  полезный фрукт.  \nЯблоко  - доступно  "
	if err := os.WriteFile(path, []byte(before), 0600); err != nil {
		t.Fatal(err)
	}
	a, r, key := terminal(t)
	a.OpenInitial(path)
	key(tcell.KeyF11, 0)
	want := "Яблоко  полезный фрукт.\nЯблоко  - доступно"
	if got := r.area.GetText(); got != want {
		t.Fatalf("formatted text: got %q, want %q", got, want)
	}
	key(tcell.KeyF11, 0)
	if got := r.area.GetText(); got != want {
		t.Fatalf("second format: got %q", got)
	}
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != before || a.document.Modified() {
		t.Fatalf("undo: got %q, modified=%v", got, a.document.Modified())
	}
}

func TestTerminalFormatPreservesURIWithoutSlashes(t *testing.T) {
	a, r, key := terminal(t)
	before := "Данные data:text/plain,hello;world ,готово!"
	typeText(key, before)
	key(tcell.KeyF11, 0)
	want := "Данные data:text/plain,hello;world , готово!"
	if got := r.area.GetText(); got != want {
		t.Fatalf("formatted text: got %q, want %q", got, want)
	}
	key(tcell.KeyF11, 0)
	if got := r.area.GetText(); got != want {
		t.Fatalf("second format: got %q", got)
	}
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != before {
		t.Fatalf("undo: got %q", got)
	}
}

func TestTerminalFormatKeepsAmbiguousCapitalizedRow(t *testing.T) {
	path := filepath.Join(t.TempDir(), "single-row.txt")
	before := "Проект  исходный статус.  \n\nСегодня  хорошая погода.  \n\nЭто  обычная фраза.  "
	if err := os.WriteFile(path, []byte(before), 0600); err != nil {
		t.Fatal(err)
	}
	a, r, key := terminal(t)
	a.OpenInitial(path)
	key(tcell.KeyF11, 0)
	want := "Проект  исходный статус.\n\nСегодня  хорошая погода.\n\nЭто обычная фраза."
	if got := r.area.GetText(); got != want {
		t.Fatalf("formatted text: got %q, want %q", got, want)
	}
	key(tcell.KeyF11, 0)
	if got := r.area.GetText(); got != want {
		t.Fatalf("second format: got %q", got)
	}
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != before || a.document.Modified() {
		t.Fatalf("undo: got %q, modified=%v", got, a.document.Modified())
	}
}

func TestTerminalFormatPreservesDomainWithPort(t *testing.T) {
	a, r, key := terminal(t)
	before := "Адрес example.com:8080/path?x=1,2 ,дальше!"
	typeText(key, before)
	key(tcell.KeyF11, 0)
	want := "Адрес example.com:8080/path?x=1,2 , дальше!"
	if got := r.area.GetText(); got != want {
		t.Fatalf("formatted text: got %q, want %q", got, want)
	}
	key(tcell.KeyF11, 0)
	if got := r.area.GetText(); got != want {
		t.Fatalf("second format: got %q", got)
	}
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != before {
		t.Fatalf("undo: got %q", got)
	}
}

func TestTerminalFormatPreservesInternationalDomainsWithPorts(t *testing.T) {
	a, r, key := terminal(t)
	before := "Сайт Пример.Бел:8080/путь?x=1,2 ,дальше!"
	typeText(key, before)
	key(tcell.KeyF11, 0)
	want := "Сайт Пример.Бел:8080/путь?x=1,2 , дальше!"
	if got := r.area.GetText(); got != want {
		t.Fatalf("formatted text: got %q, want %q", got, want)
	}
	key(tcell.KeyF11, 0)
	if got := r.area.GetText(); got != want {
		t.Fatalf("second format: got %q", got)
	}
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != before {
		t.Fatalf("undo: got %q", got)
	}
}

func TestTerminalFormatKeepsDottedWordsAsPotentialURL(t *testing.T) {
	a, r, key := terminal(t)
	before := "Привет.Мир !  "
	typeText(key, before)
	key(tcell.KeyF11, 0)
	want := "Привет.Мир !"
	if got := r.area.GetText(); got != want {
		t.Fatalf("formatted text: got %q, want %q", got, want)
	}
	key(tcell.KeyF11, 0)
	if got := r.area.GetText(); got != want {
		t.Fatalf("second format: got %q", got)
	}
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != before {
		t.Fatalf("undo: got %q", got)
	}
}
