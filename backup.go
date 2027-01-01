package main

import (
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"promptedit/internal/store"
)

func (a *App) PickBackupDirectory() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择备份目录",
	})
}

func (a *App) BackupInfo() (store.BackupSettings, error) {
	return a.withBackupWorkspace(store.GetBackupSettings)
}

func (a *App) SaveBackupSettings(enabled bool, directory string, intervalMinutes int) (store.BackupSettings, error) {
	settings, err := a.withBackupWorkspace(func(dir string) (store.BackupSettings, error) {
		return store.SetBackupSettings(dir, enabled, directory, intervalMinutes)
	})
	if err == nil && enabled {
		a.wakeBackup()
	}
	return settings, err
}

func (a *App) BackupNow() (store.BackupSettings, error) {
	return a.runBackup(true)
}

func (a *App) runBackup(force bool) (store.BackupSettings, error) {
	return a.withBackupWorkspace(func(dir string) (store.BackupSettings, error) {
		return store.RunBackup(dir, force)
	})
}

func (a *App) withBackupWorkspace(fn func(string) (store.BackupSettings, error)) (store.BackupSettings, error) {
	// ChangeStorage takes the same lock first. Keep the binding stable without
	// holding storageMu across filesystem checks or the backup itself.
	a.backupMu.Lock()
	defer a.backupMu.Unlock()
	if a.backupCtx != nil && a.backupCtx.Err() != nil {
		return store.BackupSettings{}, a.backupCtx.Err()
	}
	a.storageMu.Lock()
	dir, err := a.location.Dir, a.locationErr
	a.storageMu.Unlock()
	if err != nil {
		return store.BackupSettings{}, err
	}
	if !filepath.IsAbs(dir) {
		return store.BackupSettings{}, errors.New("存储目录必须是绝对路径")
	}
	info, err := os.Stat(filepath.Join(dir, "workspace.json"))
	if err != nil {
		return store.BackupSettings{}, err
	}
	if !info.Mode().IsRegular() {
		return store.BackupSettings{}, errors.New("workspace.json 不是普通文件")
	}
	return fn(dir)
}

func (a *App) wakeBackup() {
	select {
	case a.backupWake <- struct{}{}:
	default:
	}
}

func (a *App) startBackups(parent context.Context) {
	a.backupCtx, a.backupCancel = context.WithCancel(parent)
	a.backupWake = make(chan struct{}, 1)
	a.backupDone = make(chan struct{})
	a.wakeBackup()
	go func() {
		defer close(a.backupDone)
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-a.backupCtx.Done():
				return
			case <-ticker.C:
			case <-a.backupWake:
			}
			// A new workspace may not exist until the first frontend Run.
			if _, err := a.runBackup(false); err != nil && !errors.Is(err, os.ErrNotExist) && !errors.Is(err, context.Canceled) {
				log.Printf("自动备份检查失败：%v", err)
			}
		}
	}()
}

func (a *App) stopBackups() {
	if a.backupCancel != nil {
		a.backupCancel()
		<-a.backupDone
		// A manual backup can still be writing after the loop exits.
		a.backupMu.Lock()
		a.backupMu.Unlock()
	}
}
