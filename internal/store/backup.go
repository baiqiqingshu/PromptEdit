package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type BackupSettings struct {
	Enabled         bool   `json:"enabled"`
	Directory       string `json:"directory"`
	IntervalMinutes int    `json:"intervalMinutes"`
	LastBackup      string `json:"lastBackup"`
	LastFile        string `json:"lastFile"`
	LastError       string `json:"lastError"`
}

func checkBackupInterval(minutes int) error {
	if minutes < 1 || minutes > 525600 {
		return errors.New("备份间隔必须为 1 到 525600 分钟")
	}
	return nil
}

// saveJSON replaces the file atomically, so readers need not wait for a ZIP.
func GetBackupSettings(dir string) (BackupSettings, error) {
	s := BackupSettings{IntervalMinutes: 1440}
	data, err := os.ReadFile(filepath.Join(dir, "backup.json"))
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return BackupSettings{}, err
	}
	if err := json.Unmarshal(data, &s); err != nil {
		return BackupSettings{}, fmt.Errorf("备份设置格式错误：%w", err)
	}
	return s, checkBackupInterval(s.IntervalMinutes)
}

// Serialize the due check, archive creation and status update across processes.
func updateBackup(dir string, change func(*BackupSettings) error) (BackupSettings, error) {
	lock, err := os.OpenFile(filepath.Join(dir, "backup.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return BackupSettings{}, err
	}
	defer lock.Close()
	if err := lockFile(lock); err != nil {
		return BackupSettings{}, fmt.Errorf("锁定备份失败：%w", err)
	}
	defer unlockFile(lock)

	current, err := GetBackupSettings(dir)
	if err != nil {
		return current, err
	}
	next := current
	changeErr := change(&next)
	// A failed backup may still have updated LastError.
	if next != current {
		if err := saveJSON(filepath.Join(dir, "backup.json"), &next); err != nil {
			return current, errors.Join(changeErr, fmt.Errorf("保存备份设置失败：%w", err))
		}
	}
	return next, changeErr
}

func SetBackupSettings(dir string, enabled bool, directory string, intervalMinutes int) (BackupSettings, error) {
	return updateBackup(dir, func(s *BackupSettings) error {
		if err := checkBackupInterval(intervalMinutes); err != nil {
			return err
		}
		directory = strings.TrimSpace(directory)
		if enabled {
			if err := validateBackupDir(dir, directory); err != nil {
				return err
			}
		}
		if directory != s.Directory || (enabled && !s.Enabled) {
			s.LastBackup, s.LastFile, s.LastError = "", "", ""
		}
		s.Enabled, s.Directory, s.IntervalMinutes = enabled, directory, intervalMinutes
		return nil
	})
}

func RunBackup(dir string, force bool) (BackupSettings, error) {
	if !force {
		s, err := GetBackupSettings(dir)
		if err != nil || !s.Enabled {
			return s, err
		}
	}
	return updateBackup(dir, func(s *BackupSettings) error {
		if !force {
			if !s.Enabled {
				return nil
			}
			last, err := time.Parse(time.RFC3339, s.LastBackup)
			if err == nil && time.Since(last) < time.Duration(s.IntervalMinutes)*time.Minute {
				return nil
			}
		}

		file, err := writeBackup(dir, s.Directory)
		if err != nil {
			s.LastError = err.Error()
			return err
		}
		s.LastBackup = time.Now().UTC().Format(time.RFC3339)
		s.LastFile = file
		s.LastError = ""
		return nil
	})
}
