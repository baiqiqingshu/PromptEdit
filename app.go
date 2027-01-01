package main

import (
	"context"
	"errors"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"unicode"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"promptedit/internal/store"
)

type App struct {
	ctx           context.Context
	dirty         atomic.Bool
	templateDirty atomic.Bool

	storageMu    sync.Mutex
	location     store.Location
	locationErr  error
	existingOnly bool
	windows      windowCommands

	backupMu     sync.Mutex
	backupCtx    context.Context
	backupCancel context.CancelFunc
	backupWake   chan struct{}
	backupDone   chan struct{}
}

const existingWindowArg = "--existing-workspace"

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.storageMu.Lock()
	a.location, a.locationErr = store.ResolveLocation()
	a.existingOnly = len(os.Args) == 2 && os.Args[1] == existingWindowArg
	a.windows.gate = make(chan struct{}, 1)
	a.storageMu.Unlock()
	a.startBackups(ctx)
	a.startWindowCommands(ctx)
}

func (a *App) Run(request string) (string, error) {
	a.storageMu.Lock()
	defer a.storageMu.Unlock()
	if a.locationErr != nil && a.location.Mode == "custom" {
		// Retry a reconnected drive without following an external storage switch.
		resolved, err := store.ResolveLocation()
		if resolved.Mode == "custom" && resolved.Dir == a.location.Dir {
			a.locationErr = err
		}
	}
	if a.locationErr != nil {
		return "", a.locationErr
	}
	// An unplugged drive must not be replaced by a fresh example workspace.
	if a.existingOnly || a.location.Mode == "custom" {
		return store.RunExistingAt(a.location.Dir, request)
	}
	return store.RunAt(a.location.Dir, request)
}

func (a *App) StorageInfo() (store.Location, error) {
	a.storageMu.Lock()
	defer a.storageMu.Unlock()
	if a.location.Mode == "custom" {
		return a.location, nil
	}
	return a.location, a.locationErr
}

func (a *App) CheckWorkspace(dir string) error {
	return store.CheckWorkspace(dir)
}

func (a *App) OpenWorkspaceWindow(dir string) error {
	if err := a.CheckWorkspace(dir); err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, existingWindowArg)
	cmd.Env = append(os.Environ(), "PROMPTTREE_HOME=", "PROMPTEDIT_HOME="+filepath.Clean(dir))
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}

func (a *App) ChangeStorage(mode, dir string, copyCurrent bool) (store.Location, error) {
	return a.changeStorage(mode, dir, copyCurrent, false)
}

func (a *App) SwitchWorkspace(mode, dir string) (store.Location, error) {
	return a.changeStorage(mode, dir, false, true)
}

func (a *App) changeStorage(mode, dir string, copyCurrent, existingOnly bool) (store.Location, error) {
	a.backupMu.Lock()
	defer a.backupMu.Unlock()
	a.storageMu.Lock()
	defer a.storageMu.Unlock()
	// Never wait for a frontend acknowledgement while holding storageMu:
	// the frontend may need Run to finish the command.
	select {
	case a.windows.gate <- struct{}{}:
		defer func() { <-a.windows.gate }()
	default:
		return store.Location{}, errors.New("窗口命令执行中，请稍后再切换工作区")
	}
	if a.locationErr != nil && (a.location.Mode != "custom" || copyCurrent) {
		return store.Location{}, a.locationErr
	}
	var next store.Location
	var err error
	if existingOnly {
		next, err = store.SwitchLocation(a.location, mode, dir)
	} else {
		next, err = store.ChangeLocation(a.location, mode, dir, copyCurrent)
	}
	if err != nil {
		return store.Location{}, err
	}
	a.location = next
	a.existingOnly = existingOnly
	a.locationErr = nil
	a.wakeBackup()
	return next, nil
}

func (a *App) PickDirectory() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择存储目录",
	})
}

func (a *App) PickProjectDirectory() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择项目文件夹",
	})
}

func (a *App) OpenStorage() error {
	a.storageMu.Lock()
	defer a.storageMu.Unlock()
	if a.locationErr != nil {
		return a.locationErr
	}
	dir := a.location.Dir
	if !filepath.IsAbs(dir) {
		return errors.New("存储目录必须是绝对路径")
	}
	info, err := os.Stat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return errors.New("存储路径不是目录")
	}
	return openExplorer(dir)
}

func openExplorer(dir string) error {
	root := os.Getenv("SystemRoot")
	if !filepath.IsAbs(root) {
		return errors.New("无法定位 Windows 资源管理器")
	}
	cmd := exec.Command(filepath.Join(root, "explorer.exe"), filepath.Clean(dir))
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}

func (a *App) OpenWebLink(raw string) error {
	if strings.ContainsFunc(raw, unicode.IsControl) {
		return errors.New("网址不能包含控制字符")
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return errors.New("请输入包含主机名的 HTTP 或 HTTPS 绝对网址")
	}
	runtime.BrowserOpenURL(a.ctx, raw)
	return nil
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

func (a *App) SetTemplateDirty(dirty bool) {
	a.templateDirty.Store(dirty)
}

func (a *App) beforeClose(ctx context.Context) bool {
	if !a.dirty.Load() && !a.templateDirty.Load() {
		return false
	}
	runtime.EventsEmit(ctx, "flush-before-close")
	return true
}

// Quit is the frontend's acknowledgement that the final save succeeded.
func (a *App) Quit() {
	a.SetDirty(false)
	a.SetTemplateDirty(false)
	runtime.Quit(a.ctx)
}
