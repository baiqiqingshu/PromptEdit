//go:build !windows

package windowctl

import (
	"context"
	"errors"
)

func Start(context.Context, func(Request) (Result, error)) error { return nil }

func Run(Request, uint32) (any, error) {
	return nil, errors.New("窗口控制仅支持 Windows")
}
