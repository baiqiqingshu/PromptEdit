package windowctl

import (
	"errors"
	"path/filepath"
	"strings"
)

var ErrWorkspace = errors.New("窗口不属于当前工作区")

type Request struct {
	Op  string `json:"op"`
	ID  string `json:"id"`
	Dir string `json:"dir"`
}

type Result struct {
	ID   string `json:"id"`
	Page string `json:"page"`
}

type Window struct {
	PID uint32 `json:"pid"`
	Result
}

func (r Request) validate() error {
	switch r.Op {
	case "windows", "focus", "refresh":
	case "open":
		if strings.TrimSpace(r.ID) == "" {
			return errors.New("open 需要 id")
		}
	default:
		return errors.New("不支持的窗口操作")
	}
	if !filepath.IsAbs(r.Dir) {
		return errors.New("工作区目录必须是绝对路径")
	}
	return nil
}
