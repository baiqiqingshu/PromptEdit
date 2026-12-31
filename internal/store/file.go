package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Run resolves the CLI's workspace for each request.
func Run(requestJSON string) (string, error) {
	location, err := ResolveLocation()
	if err != nil {
		return "", err
	}
	return RunAt(location.Dir, requestJSON)
}

// RunAt serializes a transaction at the caller's pinned location.
func RunAt(dir, requestJSON string) (string, error) {
	return runAt(dir, requestJSON, false)
}

func RunExistingAt(dir, requestJSON string) (string, error) {
	return runAt(dir, requestJSON, true)
}

func runAt(dir, requestJSON string, existingOnly bool) (string, error) {
	var q request
	if err := json.Unmarshal([]byte(requestJSON), &q); err != nil {
		return "", fmt.Errorf("请求格式错误：%w", err)
	}
	if existingOnly {
		if err := checkWorkspaceFile(dir); err != nil {
			return "", err
		}
	} else if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	release, err := lockWorkspace(dir)
	if err != nil {
		return "", err
	}
	defer release()

	path := filepath.Join(dir, "workspace.json")
	var s State
	_, err = readWorkspace(path, &s)
	fresh := !existingOnly && errors.Is(err, os.ErrNotExist)
	if fresh {
		s = example()
	} else if err != nil {
		return "", err
	}
	write := q.Op != "list" && q.Op != "preview"
	if write && q.Revision != nil && *q.Revision != s.Revision {
		return "", fmt.Errorf("版本冲突：当前版本为 %d，请刷新后重试", s.Revision)
	}
	out := response{State: &s}
	if err := s.apply(q, &out); err != nil {
		return "", err
	}
	if write {
		s.Revision++
	}
	if fresh || write {
		if err := saveJSON(path, &s); err != nil {
			return "", fmt.Errorf("保存工作区失败：%w", err)
		}
	}
	result, err := json.Marshal(out)
	return string(result), err
}

func checkWorkspaceFile(dir string) error {
	if !filepath.IsAbs(dir) {
		return errors.New("工作区目录必须为绝对路径")
	}
	info, err := os.Lstat(filepath.Join(dir, "workspace.json"))
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("workspace.json 不是普通文件")
	}
	return nil
}

func CheckWorkspace(dir string) error {
	if err := checkWorkspaceFile(dir); err != nil {
		return err
	}
	_, err := readWorkspace(filepath.Join(dir, "workspace.json"), &State{})
	return err
}

func lockWorkspace(dir string) (func(), error) {
	// The lock file stays in place even when workspace.json is replaced.
	lock, err := os.OpenFile(filepath.Join(dir, "workspace.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err := lockFile(lock); err != nil {
		lock.Close()
		return nil, fmt.Errorf("锁定工作区失败：%w", err)
	}
	return func() {
		unlockFile(lock)
		lock.Close()
	}, nil
}

// Return the original bytes as well, so a copy preserves unknown fields.
func readWorkspace(path string, s *State) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, s); err != nil {
		return nil, fmt.Errorf("工作区格式错误：%w", err)
	}
	if s.Nodes == nil || s.Templates == nil || s.History == nil {
		return nil, errors.New("工作区数据不完整，未覆盖原文件")
	}
	for i := range s.Nodes {
		n := &s.Nodes[i]
		if n.Tags == nil {
			n.Tags = []string{}
		}
		if n.TemplateIDs == nil {
			n.TemplateIDs = []string{}
		}
		if n.Params == nil {
			n.Params = map[string]string{}
		}
	}
	for i := range s.History {
		h := &s.History[i]
		if h.Tags == nil {
			h.Tags = []string{}
		}
		if h.UpdatedAt == "" {
			h.UpdatedAt = h.CreatedAt
		}
	}
	return data, nil
}

func saveJSON(path string, value any) error {
	f, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+"-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(value)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
