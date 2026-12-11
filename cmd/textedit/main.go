package main

import (
	"fmt"
	"os"

	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/editor"
	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/lint"
	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/preview"

	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/document"
)

func main() {
	if len(os.Args) > 2 {
		fmt.Fprintln(os.Stderr, "Использование: textedit [путь]")
		os.Exit(2)
	}
	renderer := editor.NewRenderer()

	linter, err := lint.NewHunspellLinter()
	var l lint.Linter = lint.NewTextLinter(nil)
	if err == nil {
		l = linter
	}
	compiler := preview.NewTypstCLIAdapter("typst")
	app := editor.NewAppContext(document.NewFileSystemAPI(), renderer, l, compiler)

	if len(os.Args) == 2 {
		app.OpenInitial(os.Args[1])
	}
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
