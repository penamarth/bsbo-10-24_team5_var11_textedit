package preview

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"html"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/calllog"
	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/document"
)

type Result struct {
	Content      string // Готовый отформатированный текст страницы для tview
	ErrorMessage string // Ошибки синтаксиса Typst
	Success      bool
}

type Compiler interface {
	Compile(ctx context.Context, doc *document.Document) (Result, error)
}

type TypstCLIAdapter struct {
	binPath string
	timeout time.Duration
}

func NewTypstCLIAdapter(binPath string) *TypstCLIAdapter {
	if binPath == "" {
		binPath = "typst"
	}
	return &TypstCLIAdapter{
		binPath: binPath,
		timeout: 5 * time.Second,
	}
}

func (a *TypstCLIAdapter) Compile(ctx context.Context, doc *document.Document) (Result, error) {
	calllog.Call("TypstCLIAdapter.Compile(ctx context.Context, doc *document.Document)")

	ctx, cancel := context.WithTimeout(ctx, a.timeout)
	defer cancel()

	// Компилируем документ через Typst CLI в HTML-представление (с вычислением всех скриптов и разметки)
	cmd := exec.CommandContext(ctx, a.binPath, "compile", "--format", "html", "--features", "html", "-", "-")
	cmd.Stdin = strings.NewReader(doc.Text())

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			msg := strings.TrimSpace(stderr.String())
			if msg == "" {
				msg = "Ошибка компиляции Typst"
			}
			return Result{Success: false, ErrorMessage: msg}, nil
		}
		return Result{}, fmt.Errorf("утилита typst недоступна: %w", err)
	}

	rendered := htmlToTviewPage(stdout.String())
	return Result{
		Content: rendered,
		Success: true,
	}, nil
}

var (
	reHead    = regexp.MustCompile(`(?s)<head>.*?</head>`)
	reH1      = regexp.MustCompile(`(?s)<h1[^>]*>(.*?)</h1>`)
	reH2      = regexp.MustCompile(`(?s)<h2[^>]*>(.*?)</h2>`)
	reH3      = regexp.MustCompile(`(?s)<h3[^>]*>(.*?)</h3>`)
	reStrong  = regexp.MustCompile(`(?s)<strong[^>]*>(.*?)</strong>`)
	reEm      = regexp.MustCompile(`(?s)<em[^>]*>(.*?)</em>`)
	reLi      = regexp.MustCompile(`(?s)<li[^>]*>(.*?)</li>`)
	reP       = regexp.MustCompile(`(?s)<p[^>]*>(.*?)</p>`)
	reBr      = regexp.MustCompile(`<br\s*/?>`)
	reAllTags = regexp.MustCompile(`<[^>]+>`)
)

// htmlToTviewPage превращает скомпилированный HTML от Typst в читаемую страницу для терминала.
func htmlToTviewPage(rawHTML string) string {
	s := reHead.ReplaceAllString(rawHTML, "")

	// Форматируем заголовки, списки и выделения в теги tview
	s = reH1.ReplaceAllString(s, "\n[::b][yellow]$1[-:-:-]\n"+strings.Repeat("─", 30)+"\n")
	s = reH2.ReplaceAllString(s, "\n[::b][aqua]$1[-:-:-]\n")
	s = reH3.ReplaceAllString(s, "\n[::b]$1[-:-:-]\n")
	s = reStrong.ReplaceAllString(s, "[::b]$1[::-]")
	s = reEm.ReplaceAllString(s, "[::i]$1[::-]")
	s = reLi.ReplaceAllString(s, "  • $1\n")
	s = reP.ReplaceAllString(s, "$1\n\n")
	s = reBr.ReplaceAllString(s, "\n")

	// Удаляем оставшиеся служебные HTML-теги
	s = reAllTags.ReplaceAllString(s, "")
	s = html.UnescapeString(s)

	// Убираем лишние пустые строки по краям
	lines := strings.Split(s, "\n")
	var clean []string
	emptyCount := 0
	for _, line := range lines {
		trimmed := strings.TrimRight(line, " \r\t")
		if trimmed == "" {
			emptyCount++
			if emptyCount <= 1 {
				clean = append(clean, "")
			}
		} else {
			emptyCount = 0
			clean = append(clean, trimmed)
		}
	}

	body := strings.TrimSpace(strings.Join(clean, "\n"))
	if body == "" {
		return "[gray](Пустая страница)[-]"
	}
	return "\n" + body + "\n"
}
