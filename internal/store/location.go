package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type Location struct {
	Mode        string `json:"mode"`
	Dir         string `json:"dir"`
	DefaultDir  string `json:"defaultDir"`
	PortableDir string `json:"portableDir"`
}

type storageConfig struct {
	Mode string `json:"mode"`
	Dir  string `json:"dir,omitempty"`
}

const portableMarker = "PromptTree portable workspace v1: 6025eb7e-6739-44d8-a0ce-d9f150105491\n"

// Discover paths without touching the user profile: portable and env must
// also work when the profile is unavailable.
func locationPaths() (Location, error) {
	var loc Location
	if base, err := os.UserConfigDir(); err == nil && filepath.IsAbs(base) {
		loc.DefaultDir = filepath.Join(base, "PromptTree")
	}
	exe, err := os.Executable()
	if err != nil {
		return loc, err
	}
	loc.PortableDir = filepath.Join(filepath.Dir(exe), "data")
	return loc, nil
}

func (loc Location) markerPath() string {
	return filepath.Join(filepath.Dir(loc.PortableDir), "prompttree.portable")
}

func (loc Location) checkMarker(requireAvailable bool) (bool, error) {
	path := loc.markerPath()
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if info.Mode().IsRegular() && info.Size() == int64(len(portableMarker)) {
		data, err := os.ReadFile(path)
		if err != nil {
			return false, err
		}
		if string(data) == portableMarker {
			return true, nil
		}
	}
	if requireAvailable {
		return false, fmt.Errorf("无法使用 %s，请先检查并移走同名文件", path)
	}
	return false, nil
}

// The new variable wins, but both must be unset to unlock storage changes.
func workspaceEnv() (home, names string) {
	home = os.Getenv("PROMPTEDIT_HOME")
	legacy := os.Getenv("PROMPTTREE_HOME")
	switch {
	case home != "" && legacy != "":
		return home, "PROMPTEDIT_HOME 和 PROMPTTREE_HOME"
	case home != "":
		return home, "PROMPTEDIT_HOME"
	case legacy != "":
		return legacy, "PROMPTTREE_HOME"
	default:
		return "", ""
	}
}

func ResolveLocation() (Location, error) {
	loc, err := locationPaths()
	if home, _ := workspaceEnv(); home != "" {
		loc.Mode = "env"
		loc.Dir, err = filepath.Abs(home)
		return loc, err
	}
	if err != nil {
		return loc, err
	}
	portable, err := loc.checkMarker(false)
	if err != nil {
		return loc, fmt.Errorf("无法检查便携标记：%w", err)
	}
	if portable {
		loc.Mode, loc.Dir = "portable", loc.PortableDir
		return loc, nil
	}
	if loc.DefaultDir == "" {
		return loc, errors.New("无法确定用户配置目录，可设置 PROMPTEDIT_HOME 指向工作区")
	}
	path := filepath.Join(loc.DefaultDir, "storage.json")
	var cfg storageConfig
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		cfg.Mode = "default"
	} else if err != nil {
		return loc, fmt.Errorf("无法检查存储配置：%w", err)
	} else {
		if !info.Mode().IsRegular() {
			return loc, fmt.Errorf("存储配置 %s 不是普通文件，请检查或移走它", path)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return loc, fmt.Errorf("无法读取存储配置：%w", err)
		}
		if err := json.Unmarshal(data, &cfg); err != nil {
			return loc, fmt.Errorf("请修复或备份后移走 %s，也可设置 PROMPTEDIT_HOME：%w", path, err)
		}
	}
	switch {
	case cfg.Mode == "default" && cfg.Dir == "":
		loc.Mode, loc.Dir = "default", loc.DefaultDir
	case cfg.Mode == "custom" && filepath.IsAbs(cfg.Dir):
		loc.Mode, loc.Dir = "custom", filepath.Clean(cfg.Dir)
		info, err := os.Stat(loc.Dir)
		if err != nil {
			return loc, fmt.Errorf("自定义目录不可用，请重新连接磁盘或更改 %s：%w", path, err)
		}
		if !info.IsDir() {
			return loc, fmt.Errorf("%s 不是目录，请更改 %s", loc.Dir, path)
		}
	default:
		return loc, fmt.Errorf("存储配置无效，请修复或备份后移走 %s，也可设置 PROMPTEDIT_HOME", path)
	}
	return loc, nil
}

// ChangeLocation does not require resolving the old config again: an explicit
// switch without copying can recover from a broken config or offline drive.
func ChangeLocation(current Location, mode, dir string, copyCurrent bool) (Location, error) {
	return changeLocation(current, mode, dir, copyCurrent, false)
}

func SwitchLocation(current Location, mode, dir string) (Location, error) {
	return changeLocation(current, mode, dir, false, true)
}

func changeLocation(current Location, mode, dir string, copyCurrent, existingOnly bool) (Location, error) {
	if _, names := workspaceEnv(); names != "" {
		return current, fmt.Errorf("请先取消 %s 并重启程序", names)
	}
	if current.Mode == "env" {
		return current, errors.New("当前工作区由环境变量指定，请先重启程序")
	}
	next, err := locationPaths()
	if err != nil {
		return current, err
	}
	if mode != "portable" && next.DefaultDir == "" {
		return current, errors.New("无法确定用户配置目录")
	}
	next.Mode = mode
	cfg := storageConfig{Mode: mode}
	var marked bool
	switch mode {
	case "default":
		next.Dir = next.DefaultDir
	case "portable":
		next.Dir = next.PortableDir
		marked, err = next.checkMarker(true)
		if err != nil {
			return current, err
		}
	case "custom":
		if !filepath.IsAbs(dir) {
			return current, errors.New("自定义目录必须为绝对路径")
		}
		next.Dir = filepath.Clean(dir)
		cfg.Dir = next.Dir
	default:
		return current, errors.New("未知存储模式")
	}
	if existingOnly && (!filepath.IsAbs(dir) || filepath.Clean(dir) != next.Dir) {
		return current, errors.New("工作区目录与存储模式不匹配")
	}
	if err := prepareWorkspace(current, next, copyCurrent, existingOnly); err != nil {
		return current, err
	}
	if mode == "portable" {
		if !marked {
			if err := writeNew(next.markerPath(), []byte(portableMarker)); err != nil {
				return current, fmt.Errorf("无法创建便携标记，不会覆盖同名文件：%w", err)
			}
		}
		return next, nil
	}
	if !existingOnly || mode != "default" {
		if err := os.MkdirAll(next.DefaultDir, 0700); err != nil {
			return current, err
		}
	}
	if err := saveJSON(filepath.Join(next.DefaultDir, "storage.json"), cfg); err != nil {
		return current, fmt.Errorf("保存存储配置失败：%w", err)
	}
	// The marker has priority over storage.json. Remove it only after the
	// non-portable setting has been committed and its ownership checked.
	marked, err = next.checkMarker(false)
	if err != nil {
		return current, err
	}
	if marked {
		if err := os.Remove(next.markerPath()); err != nil {
			return current, fmt.Errorf("无法移除便携标记：%w", err)
		}
	}
	return next, nil
}

func prepareWorkspace(current, next Location, copyCurrent, existingOnly bool) error {
	var data []byte
	if copyCurrent {
		if current.Dir == "" {
			return errors.New("无法确定源目录，请改为直接切换")
		}
		// Never hold two workspace locks: the paths may even alias one another.
		release, err := lockWorkspace(current.Dir)
		if err != nil {
			return err
		}
		data, err = readWorkspace(filepath.Join(current.Dir, "workspace.json"), &State{})
		release()
		if err != nil {
			return fmt.Errorf("读取源工作区失败：%w", err)
		}
	}
	if existingOnly {
		if err := checkWorkspaceFile(next.Dir); err != nil {
			return err
		}
	} else if err := os.MkdirAll(next.Dir, 0700); err != nil {
		return err
	}
	release, err := lockWorkspace(next.Dir)
	if err != nil {
		return err
	}
	defer release()
	path := filepath.Join(next.Dir, "workspace.json")
	info, err := os.Lstat(path)
	if err == nil {
		if copyCurrent {
			return errors.New("目标工作区已存在，不会覆盖，请改为直接切换")
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%s 不是普通文件", path)
		}
		if _, err := readWorkspace(path, &State{}); err != nil {
			return err
		}
		writable, err := os.OpenFile(path, os.O_WRONLY, 0)
		if err != nil {
			return fmt.Errorf("目标工作区不可写：%w", err)
		}
		writable.Close()
		// A pre-existing lock file alone doesn't prove we can save here.
		f, err := os.CreateTemp(next.Dir, ".workspace-check-*")
		if err != nil {
			return err
		}
		f.Close()
		return os.Remove(f.Name())
	}
	if existingOnly || !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if !copyCurrent {
		data, err = json.Marshal(example())
		if err != nil {
			return err
		}
	}
	return writeNew(path, data)
}

// O_EXCL also works on removable filesystems without hard-link support.
func writeNew(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(path)
	}
	return err
}
