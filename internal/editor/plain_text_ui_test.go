package editor

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestTerminalFormatPlainText(t *testing.T) {
	cases := []struct {
		name, before, want string
		file               bool
	}{
		{"new document", "Привет  ,мир !", "Привет, мир!", false},
		{"prose in a file", "  Это  обычная фраза.\r\n\nследующая строка\t ", "  Это обычная фраза.\r\n\nследующая строка", true},
		{"numbers and URLs", "  Цена 3,14 ,ссылка https://typst.app/a,b?x=1.2&y=3,4 !  ", "  Цена 3,14, ссылка https://typst.app/a,b?x=1.2&y=3,4 !", false},
		{"aligned and ambiguous rows", "Имя Фамилия  Город  \nИван Петров  Москва \r\nA\t, B\tC \rИмя  Возраст  \n\nЭто  обычная фраза здесь.  ", "Имя Фамилия  Город\nИван Петров  Москва\r\nA\t, B\tC\rИмя  Возраст\n\nЭто обычная фраза здесь.", true},
		{"common punctuation", "Привет ,мир. Как дела?Хорошо ;спасибо :пока !", "Привет, мир. Как дела? Хорошо; спасибо: пока!", false},
		{"quotes and brackets", "Она сказала:«Привет ,мир!» (Да ! )", "Она сказала: «Привет, мир!» (Да!)", false},
		{"ambiguous punctuation columns and numbers", "Имя:  Город  \n\nсумма 3 ,14 и 2.75 ,готово!  ", "Имя:  Город\n\nсумма 3 ,14 и 2.75, готово!", true},
		{"other link forms", "Адрес mailto:team@example.com ,сайт example.com/path?a=1,2 !", "Адрес mailto:team@example.com , сайт example.com/path?a=1,2 !", false},
		{"single column header", "Имя Фамилия  Город  \n\nЭто  обычная фраза.  ", "Имя Фамилия  Город\n\nЭто обычная фраза.", true},
		{"unpunctuated ambiguous row", "имя фамилия  город  \n\nЭто  обычная фраза.  ", "имя фамилия  город\n\nЭто обычная фраза.", true},
		{"apostrophe in URL", "Адрес https://example.com/a'b?x=1,2 ,дальше!", "Адрес https://example.com/a'b?x=1,2 , дальше!", false},
		{"leading decimal separator", "Цена .5 ,да!", "Цена .5, да!", false},
		{"internationalized link", "Сайт пример.рф/путь?цена=3,14 ,дальше!", "Сайт пример.рф/путь?цена=3,14 , дальше!", false},
		{"URL boundary before punctuation", "Текст ,ссылка https://example.com/path !", "Текст, ссылка https://example.com/path !", false},
		{"aligned single spaces", "градус :значение  \nпогода :хорошая  ", "градус :значение\nпогода :хорошая", true},
		{"aligned emoji grapheme", "👩‍💻  текст слова.  \nXX  текст слова.  ", "👩‍💻  текст слова.\nXX  текст слова.", true},
		{"aligned indentation tabs", "\tXX  текст слова.  \n    YY  текст слова.  ", "\tXX  текст слова.\n    YY  текст слова.", true},
		{"prose beside another line", "Привет  ,мир !\nСлишком хорошо", "Привет, мир!\nСлишком хорошо", true},
		{"ambiguous lowercase row", "проект  исходный статус.  \n\nЭто  обычная фраза.  ", "проект  исходный статус.\n\nЭто обычная фраза.", true},
		{"international domain case", "Сайты пример.Рф/путь?x=1,2 и пример.Рф ,готово!", "Сайты пример.Рф/путь?x=1,2 и пример.Рф , готово!", false},
		{"columns with dash field", "Яблоко  полезный фрукт.  \nЯблоко  - доступно  ", "Яблоко  полезный фрукт.\nЯблоко  - доступно", true},
		{"URI without slashes", "Данные data:text/plain,hello;world ,готово!", "Данные data:text/plain,hello;world , готово!", false},
		{"ambiguous capitalized row", "Проект  исходный статус.  \n\nСегодня  хорошая погода.  \n\nЭто  обычная фраза.  ", "Проект  исходный статус.\n\nСегодня  хорошая погода.\n\nЭто обычная фраза.", true},
		{"domain with port", "Адрес example.com:8080/path?x=1,2 ,дальше!", "Адрес example.com:8080/path?x=1,2 , дальше!", false},
		{"international domain with port", "Сайт Пример.Бел:8080/путь?x=1,2 ,дальше!", "Сайт Пример.Бел:8080/путь?x=1,2 , дальше!", false},
		{"dotted words as potential URL", "Привет.Мир !  ", "Привет.Мир !", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a, r, key := terminal(t)
			var path string
			if tc.file {
				path = filepath.Join(t.TempDir(), "document.txt")
				if err := os.WriteFile(path, []byte(tc.before), 0600); err != nil {
					t.Fatal(err)
				}
				a.OpenInitial(path)
			} else {
				typeText(key, tc.before)
			}
			key(tcell.KeyCtrlG, 0)
			if got := r.area.GetText(); got != tc.want || a.document.Text() != tc.want || !a.document.Modified() {
				t.Fatalf("format: area=%q document=%q modified=%v; want %q", got, a.document.Text(), a.document.Modified(), tc.want)
			}
			key(tcell.KeyCtrlG, 0)
			if got := r.area.GetText(); got != tc.want {
				t.Fatalf("second format: got %q, want %q", got, tc.want)
			}
			key(tcell.KeyCtrlZ, 0)
			wantModified := !tc.file
			if got := a.document.Text(); got != tc.before || r.area.GetText() != tc.before || a.document.Modified() != wantModified {
				t.Fatalf("undo: document=%q area=%q modified=%v", got, r.area.GetText(), a.document.Modified())
			}
			if tc.file {
				if disk, err := os.ReadFile(path); err != nil || string(disk) != tc.before {
					t.Fatalf("format changed the file: %q, %v", disk, err)
				}
			}
		})
	}
}
