package document

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"unicode/utf8"

	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/calllog"
)

type FileSystemAPI struct{}

func NewFileSystemAPI() *FileSystemAPI { return &FileSystemAPI{} }

func (*FileSystemAPI) Read(doc *Document, path string) error {
	calllog.Call("FileSystemAPI.Read(doc *Document, path string)")

	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return fmt.Errorf("открытие %q: %w", abs, err)
	}
	if !utf8.Valid(data) {
		return fmt.Errorf("файл %q не содержит корректный UTF-8", path)
	}
	bom := bytes.HasPrefix(data, []byte{0xef, 0xbb, 0xbf})
	content := data
	if bom {
		content = content[3:]
	}
	newline := "\n"
	if bytes.Contains(content, []byte("\r\n")) {
		newline = "\r\n"
	}
	// Keep original line endings in the editor so undo and save preserve them.
	text := string(content)
	doc.text, doc.savedText, doc.path = text, text, abs
	doc.bom, doc.newline, doc.original = bom, newline, data
	doc.diagnostics = nil
	return nil
}

func (*FileSystemAPI) Write(doc *Document, path string) error {
	calllog.Call("FileSystemAPI.Write(doc *Document, path string)")

	if path == "" {
		return fmt.Errorf("не указан путь сохранения")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	data := doc.original
	if doc.Modified() || data == nil {
		data = []byte(doc.text)
		if doc.bom {
			data = append([]byte{0xef, 0xbb, 0xbf}, data...)
		}
	}
	if err := writeFile(abs, data); err != nil {
		return err
	}
	doc.path, doc.savedText, doc.original = abs, doc.text, data
	return nil
}

func writeFile(path string, data []byte) error {
	target := path
	mode := os.FileMode(0600)
	info, err := os.Stat(path)
	if err == nil {
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%q не является обычным файлом", path)
		}
		mode = info.Mode().Perm()
		target, err = filepath.EvalSymlinks(path)
		if err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(target), ".textedit-*")
	if err != nil {
		return fmt.Errorf("сохранение %q: %w", path, err)
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	if _, err = tmp.Write(data); err != nil {
		return err
	}
	if err = tmp.Chmod(mode); err != nil {
		return err
	}
	if err = tmp.Sync(); err != nil {
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	if err = os.Rename(tmp.Name(), target); err != nil {
		return fmt.Errorf("сохранение %q: %w", path, err)
	}
	return nil
}
