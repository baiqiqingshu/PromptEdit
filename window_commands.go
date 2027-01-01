package main

import (
	"context"
	"crypto/rand"
	"errors"
	"log"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	wails "github.com/wailsapp/wails/v2/pkg/runtime"
	"promptedit/internal/windowctl"
)

type windowCommands struct {
	gate chan struct{} // serialises commands and ChangeStorage, independently of Run

	mu     sync.Mutex
	cancel context.CancelFunc
	closed bool
	token  string
	reply  chan windowReply
}

type windowReply struct {
	result windowctl.Result
	err    error
}

func (a *App) startWindowCommands(parent context.Context) {
	w := &a.windows
	w.mu.Lock()
	if w.closed {
		w.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(parent)
	w.cancel = cancel
	w.mu.Unlock()

	err := windowctl.Start(ctx, func(req windowctl.Request) (windowctl.Result, error) {
		return a.handleWindowCommand(ctx, req)
	})
	if err != nil {
		cancel()
		log.Printf("启动窗口控制失败：%v", err)
	}
}

func (a *App) shutdown(context.Context) {
	w := &a.windows
	w.mu.Lock()
	w.closed = true
	cancel := w.cancel
	w.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	a.stopBackups()
}

func sameWorkspace(current, requested string) bool {
	if !filepath.IsAbs(current) || !filepath.IsAbs(requested) {
		return false
	}
	current, requested = filepath.Clean(current), filepath.Clean(requested)
	return current == requested || (runtime.GOOS == "windows" && strings.EqualFold(current, requested))
}

func (a *App) handleWindowCommand(parent context.Context, req windowctl.Request) (windowctl.Result, error) {
	ctx, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()
	w := &a.windows
	select {
	case w.gate <- struct{}{}:
		defer func() { <-w.gate }()
	case <-ctx.Done():
		return windowctl.Result{}, ctx.Err()
	}
	// ChangeStorage is the only writer after startup and needs the same gate.
	if !sameWorkspace(a.location.Dir, req.Dir) {
		return windowctl.Result{}, windowctl.ErrWorkspace
	}
	if err := ctx.Err(); err != nil {
		return windowctl.Result{}, err
	}
	switch req.Op {
	case "focus", "open":
		// Wails WindowShow restores minimised windows on Windows and calls
		// SetForegroundWindow and SetFocus on the UI thread.
		wails.WindowShow(ctx)
	case "windows", "refresh":
	default:
		return windowctl.Result{}, errors.New("未知窗口命令")
	}

	token := rand.Text()
	reply := make(chan windowReply, 1)
	w.mu.Lock()
	if w.closed {
		w.mu.Unlock()
		return windowctl.Result{}, context.Canceled
	}
	if err := ctx.Err(); err != nil {
		w.mu.Unlock()
		return windowctl.Result{}, err
	}
	w.token, w.reply = token, reply
	w.mu.Unlock()
	defer func() {
		w.mu.Lock()
		w.token, w.reply = "", nil
		w.mu.Unlock()
	}()
	wails.EventsEmit(ctx, "window-command", map[string]string{
		"token": token, "op": req.Op, "id": req.ID,
	})
	select {
	case r := <-reply:
		return r.result, r.err
	case <-ctx.Done():
		return windowctl.Result{}, ctx.Err()
	}
}

func (a *App) CompleteWindowCommand(token, id, page, message string) {
	w := &a.windows
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.reply == nil || token != w.token || w.closed {
		return
	}
	var r windowReply
	if message != "" {
		r.err = errors.New(message)
	} else {
		r.result = windowctl.Result{ID: id, Page: page}
	}
	w.reply <- r
	w.reply = nil
}
