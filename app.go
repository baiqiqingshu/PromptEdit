package main

import (
	"context"
	"sync/atomic"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"prompttree/internal/store"
)

type App struct {
	ctx   context.Context
	dirty atomic.Bool
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) Run(request string) (string, error) {
	return store.Run(request)
}

func (a *App) PickFiles() ([]string, error) {
	paths, err := runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择附件",
	})
	if paths == nil {
		paths = []string{}
	}
	return paths, err
}

func (a *App) SetDirty(dirty bool) {
	a.dirty.Store(dirty)
}

func (a *App) beforeClose(ctx context.Context) bool {
	if !a.dirty.Load() {
		return false
	}
	runtime.EventsEmit(ctx, "flush-before-close")
	return true
}

// Quit is the frontend's acknowledgement that the final save succeeded.
func (a *App) Quit() {
	a.SetDirty(false)
	runtime.Quit(a.ctx)
}
