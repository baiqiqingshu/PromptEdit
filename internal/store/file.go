package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Run serializes the complete read-modify-replace transaction across processes.
func Run(requestJSON string) (string, error) {
	var q request
	if err := json.Unmarshal([]byte(requestJSON), &q); err != nil {
		return "", fmt.Errorf("请求格式错误：%w", err)
	}
	dir := os.Getenv("PROMPTTREE_HOME")
	if dir == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(base, "PromptTree")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	// The lock file stays in place even when workspace.json is replaced.
	lock, err := os.OpenFile(filepath.Join(dir, "workspace.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return "", err
	}
	defer lock.Close()
	if err := lockFile(lock); err != nil {
		return "", fmt.Errorf("锁定工作区失败：%w", err)
	}
	defer unlockFile(lock)

	path := filepath.Join(dir, "workspace.json")
	data, err := os.ReadFile(path)
	fresh := errors.Is(err, os.ErrNotExist)
	var s State
	switch {
	case fresh:
		s = example()
	case err != nil:
		return "", err
	default:
		if err := json.Unmarshal(data, &s); err != nil {
			return "", fmt.Errorf("工作区格式错误：%w", err)
		}
		if s.Nodes == nil || s.Templates == nil || s.History == nil {
			return "", errors.New("工作区数据不完整，未覆盖原文件")
		}
		for i := range s.Nodes {
			n := &s.Nodes[i]
			if n.Tags == nil {
				n.Tags = []string{}
			}
			if n.TemplateIDs == nil {
				n.TemplateIDs = []string{}
			}
		}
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
		if err := save(path, &s); err != nil {
			return "", fmt.Errorf("保存工作区失败：%w", err)
		}
	}
	result, err := json.Marshal(out)
	return string(result), err
}

func save(path string, s *State) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".workspace-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(s)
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
