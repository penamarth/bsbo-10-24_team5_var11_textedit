package editor

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func requireTypstyle(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("typstyle"); err != nil {
		t.Skip("Typstyle is not on PATH")
	}
}

func TestTerminalTypstFormatsUnsavedSourceAndUndo(t *testing.T) {
	requireTypstyle(t)
	path := filepath.Join(t.TempDir(), "document.typ")
	original := "#let sum(a,b)=a"
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	a, r, key := terminal(t)
	a.OpenInitial(path)
	r.area.Select(len(original), len(original))
	typeText(key, "+b")
	before := "#let sum(a,b)=a+b"
	r.area.Select(0, 4)
	key(tcell.KeyCtrlG, 0)
	want := "#let sum(a, b) = a + b\n"
	if got := r.area.GetText(); got != want || a.document.Text() != want || !a.document.Modified() {
		t.Fatalf("format: area=%q document=%q modified=%v", got, a.document.Text(), a.document.Modified())
	}
	if disk, err := os.ReadFile(path); err != nil || string(disk) != original {
		t.Fatalf("format changed disk: %q, %v", disk, err)
	}
	// A second, unchanged format must not add another undo step.
	key(tcell.KeyCtrlG, 0)
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != before || !a.document.Modified() {
		t.Fatalf("undo: document=%q modified=%v", got, a.document.Modified())
	}
	key(tcell.KeyCtrlY, 0)
	key(tcell.KeyF2, 0)
	if disk, err := os.ReadFile(path); err != nil || string(disk) != want {
		t.Fatalf("save: %q, %v", disk, err)
	}
}

func TestTerminalTypstSyntaxErrorPreservesSourceAndHistory(t *testing.T) {
	requireTypstyle(t)
	path := filepath.Join(t.TempDir(), "broken.typ")
	original := "#let broken("
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	a, r, key := terminal(t)
	a.OpenInitial(path)
	r.area.Select(len(original), len(original))
	key(tcell.KeyRune, '=')
	key(tcell.KeyCtrlG, 0)
	if !a.dialog || a.document.Text() != original+"=" || !a.document.Modified() {
		t.Fatalf("syntax error: dialog=%v text=%q modified=%v", a.dialog, a.document.Text(), a.document.Modified())
	}
	assertDialogContains(t, r, "Failed to parse")
	key(tcell.KeyEscape, 0)
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != original || a.document.Modified() {
		t.Fatalf("undo after syntax error: text=%q modified=%v", got, a.document.Modified())
	}
}

func assertDialogContains(t *testing.T, r *Renderer, want string) {
	t.Helper()
	assertDialogContainsAtSize(t, r, want, 100, 30)
}

func assertDialogContainsAtSize(t *testing.T, r *Renderer, want string, width, height int) {
	t.Helper()
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(width, height)
	r.pages.SetRect(0, 0, width, height)
	r.pages.Draw(screen)
	var lines []string
	for y := 0; y < height; y++ {
		var line strings.Builder
		for x := 0; x < width; x++ {
			main, _, _, _ := screen.GetContent(x, y)
			line.WriteRune(main)
		}
		lines = append(lines, line.String())
	}
	if rendered := strings.Join(lines, "\n"); !strings.Contains(rendered, want) {
		t.Fatalf("dialog does not show %q: %q", want, rendered)
	}
}

func TestTerminalTypstUnavailablePreservesSourceAndHistory(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	testTypstFailure(t, "executable file not found")
}

func TestTerminalTypstFailurePreservesSourceAndHistory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the failing formatter fixture uses a POSIX shell")
	}
	dir := t.TempDir()
	executable := filepath.Join(dir, "typstyle")
	script := "#!/bin/sh\nprintf 'partial output'\nprintf 'synthetic formatter failure' >&2\nexit 42\n"
	if err := os.WriteFile(executable, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	testTypstFailure(t, "synthetic formatter")
}

func testTypstFailure(t *testing.T, reason string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "document.typ")
	original := "source"
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	a, r, key := terminal(t)
	a.OpenInitial(path)
	r.area.Select(len(original), len(original))
	key(tcell.KeyRune, '!')
	key(tcell.KeyCtrlG, 0)
	if !a.dialog || a.document.Text() != original+"!" || !a.document.Modified() {
		t.Fatalf("failure: dialog=%v text=%q modified=%v", a.dialog, a.document.Text(), a.document.Modified())
	}
	assertDialogContains(t, r, reason)
	assertDialogContains(t, r, "ОК")
	assertDialogContainsAtSize(t, r, strings.Fields(reason)[0], 40, 15)
	assertDialogContainsAtSize(t, r, "ОК", 40, 15)
	assertDialogContains(t, r, reason) // Expanding the screen restores the message.
	if disk, err := os.ReadFile(path); err != nil || string(disk) != original {
		t.Fatalf("failure changed disk: %q, %v", disk, err)
	}
	key(tcell.KeyEscape, 0)
	key(tcell.KeyCtrlZ, 0)
	if got := a.document.Text(); got != original || a.document.Modified() {
		t.Fatalf("undo after failure: text=%q modified=%v", got, a.document.Modified())
	}
	key(tcell.KeyCtrlY, 0)
	if got := a.document.Text(); got != original+"!" {
		t.Fatalf("redo after failure: text=%q", got)
	}
}

func TestTerminalTypstLongFailureShowsReason(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the failing formatter fixture uses a POSIX shell")
	}
	dir := t.TempDir()
	executable := filepath.Join(dir, "typstyle")
	script := `#!/bin/sh
printf 'IMPORTANT REASON: broken formatter\n' >&2
i=0
while [ "$i" -lt 30 ]; do
  printf 'diagnostic line %s\n' "$i" >&2
  i=$((i+1))
done
exit 42
`
	if err := os.WriteFile(executable, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	testTypstFailure(t, "IMPORTANT REASON")
}
