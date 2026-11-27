package editor

import (
	"context"
	"time"
)

const previewDebounceDelay = 700 * time.Millisecond

func (a *AppContext) TogglePreview() {
	if a.previewOpen {
		a.ClosePreview()
		return
	}
	a.previewOpen = true
	a.renderer.OpenPreview()
	a.triggerPreviewCompile()
}

func (a *AppContext) ClosePreview() {
	a.previewOpen = false
	a.previewMu.Lock()
	if a.previewTimer != nil {
		a.previewTimer.Stop()
		a.previewTimer = nil
	}
	if a.previewCancel != nil {
		a.previewCancel()
		a.previewCancel = nil
	}
	a.previewMu.Unlock()
	a.renderer.ClosePreview()
}

func (a *AppContext) schedulePreview() {
	if !a.previewOpen {
		return
	}
	a.previewMu.Lock()
	defer a.previewMu.Unlock()

	if a.previewTimer != nil {
		a.previewTimer.Stop()
	}
	a.previewTimer = time.AfterFunc(previewDebounceDelay, a.triggerPreviewCompile)
}

func (a *AppContext) triggerPreviewCompile() {
	if !a.previewOpen {
		return
	}
	if a.compiler == nil {
		a.renderer.QueueUpdateDraw(func() {
			if a.previewOpen {
				a.renderer.ShowPreviewError("Компилятор Typst не настроен")
			}
		})
		return
	}

	text := a.document.Text()

	a.previewMu.Lock()
	if a.previewCancel != nil {
		a.previewCancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.previewCancel = cancel
	a.previewMu.Unlock()

	go func(src string) {
		res, err := a.compiler.Compile(ctx, src)
		if ctx.Err() != nil {
			return // Компиляция отменена новым вводом или закрытием панели
		}
		a.renderer.QueueUpdateDraw(func() {
			if !a.previewOpen {
				return
			}
			if err != nil {
				a.renderer.ShowPreviewError(err.Error())
				return
			}
			if !res.Success {
				a.renderer.ShowPreviewError(res.ErrorMessage)
				return
			}
			a.renderer.ShowPreview(res.Content)
		})
	}(text)
}
