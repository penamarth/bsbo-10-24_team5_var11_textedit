package editor

import (
	"context"
	"time"

	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/calllog"
)

const previewDebounceDelay = 700 * time.Millisecond

func (a *AppContext) TogglePreview() {
	calllog.Call("AppContext.TogglePreview()")

	if a.previewOpen {
		a.ClosePreview()
		return
	}
	a.previewOpen = true
	a.renderer.OpenPreview()
	a.schedulePreview(0)
}

func (a *AppContext) ClosePreview() {
	calllog.Call("AppContext.ClosePreview()")

	a.previewOpen = false
	a.cancelPreviewCompile()
	a.renderer.ClosePreview()
}

func (a *AppContext) cancelPreviewCompile() {
	if a.previewTimer != nil {
		a.previewTimer.Stop()
		a.previewTimer = nil
	}
	if a.previewCancel != nil {
		a.previewCancel()
		a.previewCancel = nil
	}
}

func (a *AppContext) schedulePreview(delay time.Duration) {
	if !a.previewOpen {
		return
	}
	a.cancelPreviewCompile()
	compiler, renderer := a.compiler, a.renderer
	if compiler == nil {
		renderer.ShowPreviewError("Компилятор Typst не настроен")
		return
	}

	// Capture editor state before the timer hands work to a background goroutine.
	snapshot := a.document.Snapshot()
	ctx, cancel := context.WithCancel(context.Background())
	a.previewCancel = cancel
	a.previewTimer = time.AfterFunc(delay, func() {
		if ctx.Err() != nil {
			return
		}
		res, err := compiler.Compile(ctx, snapshot)
		if ctx.Err() != nil {
			return
		}
		renderer.QueueUpdateDraw(func() {
			if ctx.Err() != nil {
				return
			}
			if err != nil {
				renderer.ShowPreviewError(err.Error())
				return
			}
			if !res.Success {
				renderer.ShowPreviewError(res.ErrorMessage)
				return
			}
			renderer.ShowPreview(res.Content)
		})
	})
}
