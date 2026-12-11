package calllog

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func openLog(t *testing.T, path string) func() error {
	t.Helper()
	closeLog, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := closeLog(); err != nil {
			t.Error(err)
		}
	})
	return closeLog
}

func readLog(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestDisabledLoggingHasNoSideEffects(t *testing.T) {
	t.Chdir(t.TempDir())
	Call("Document.Open(path string)")
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("disabled logging created files: %v", entries)
	}
}

func TestFormatAppendAndClose(t *testing.T) {
	path := filepath.Join(t.TempDir(), "editor.log")
	closeFirst := openLog(t, path)
	Call("AppContext.Lint()")
	Call("Document.Open(path string)")
	if err := closeFirst(); err != nil {
		t.Fatal(err)
	}
	Call("Ignored.AfterClose()")
	want := "AppContext.Lint()\nDocument.Open(path string)\n"
	if got := readLog(t, path); got != want {
		t.Fatalf("log = %q, want %q", got, want)
	}
	closeSecond := openLog(t, path)
	// An old closer must not disable the newly opened log.
	if err := closeFirst(); err != nil {
		t.Fatal(err)
	}
	Call("Document.Save(path string)")
	if err := closeSecond(); err != nil {
		t.Fatal(err)
	}
	want += "Document.Save(path string)\n"
	if got := readLog(t, path); got != want {
		t.Fatalf("appended log = %q, want %q", got, want)
	}
}

func TestOpenFailureAndAlreadyOpen(t *testing.T) {
	dir := t.TempDir()
	for _, path := range []string{dir, filepath.Join(dir, "missing", "editor.log")} {
		if closeLog, err := Open(path); err == nil || closeLog != nil {
			if closeLog != nil {
				closeLog()
			}
			t.Fatalf("Open(%q) = (%v, %v), want nil closer and error", path, closeLog == nil, err)
		}
	}
	Call("Ignored.AfterFailure()")
	path := filepath.Join(dir, "editor.log")
	closeLog := openLog(t, path)
	other := filepath.Join(dir, "other.log")
	if closeOther, err := Open(other); err == nil || closeOther != nil {
		if closeOther != nil {
			closeOther()
		}
		t.Fatal("opening a second log should fail")
	}
	if _, err := os.Stat(other); !os.IsNotExist(err) {
		t.Fatalf("second log should not be created: %v", err)
	}
	Call("Document.PlainText()")
	if err := closeLog(); err != nil {
		t.Fatal(err)
	}
	if got := readLog(t, path); got != "Document.PlainText()\n" {
		t.Fatalf("active log was changed: %q", got)
	}
}

func TestConcurrentCalls(t *testing.T) {
	path := filepath.Join(t.TempDir(), "editor.log")
	closeLog := openLog(t, path)
	const workers, calls = 16, 100
	var wg sync.WaitGroup
	for worker := range workers {
		wg.Go(func() {
			for call := range calls {
				Call(fmt.Sprintf("Worker%d.Method%d(value string)", worker, call))
			}
		})
	}
	wg.Wait()
	if err := closeLog(); err != nil {
		t.Fatal(err)
	}
	data := readLog(t, path)
	lines := strings.Split(strings.TrimSuffix(data, "\n"), "\n")
	if !strings.HasSuffix(data, "\n") || len(lines) != workers*calls {
		t.Fatalf("expected %d complete lines, got %d", workers*calls, len(lines))
	}
	counts := make(map[string]int)
	for _, line := range lines {
		counts[line]++
	}
	for worker := range workers {
		for call := range calls {
			line := fmt.Sprintf("Worker%d.Method%d(value string)", worker, call)
			if counts[line] != 1 {
				t.Fatalf("line %q appears %d times", line, counts[line])
			}
		}
	}
}

func TestCloseDuringCalls(t *testing.T) {
	path := filepath.Join(t.TempDir(), "editor.log")
	closeLog := openLog(t, path)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for range 8 {
		wg.Go(func() {
			<-start
			for range 100 {
				Call("Session.Update(text string)")
			}
		})
	}
	close(start)
	if err := closeLog(); err != nil {
		t.Fatal(err)
	}
	wg.Wait()
	data := readLog(t, path)
	if strings.ReplaceAll(data, "Session.Update(text string)\n", "") != "" {
		t.Fatalf("partial log record during close: %q", data)
	}
}

func TestWriteFailureDoesNotInterruptCaller(t *testing.T) {
	if _, err := os.Stat("/dev/full"); err != nil {
		t.Skip("requires /dev/full")
	}
	closeLog := openLog(t, "/dev/full")
	Call("Document.Save(path string)")
	if err := closeLog(); err != nil {
		t.Fatal(err)
	}
}
