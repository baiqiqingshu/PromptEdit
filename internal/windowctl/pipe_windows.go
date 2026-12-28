package windowctl

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Microsoft/go-winio"
	"golang.org/x/sys/windows"
)

const (
	root       = `\\.\pipe\`
	timeout    = 7 * time.Second // allow the desktop's 5s handler to reply
	maxMessage = 256 << 10
)

type reply struct {
	Result
	Error          string
	WrongWorkspace bool
}

func prefix() (string, string, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return "", "", err
	}
	sid := user.User.Sid.String()
	return "PromptTree-v1-" + sid + "-", sid, nil
}

// Start serves one endpoint per process. The handler checks Dir on every call.
func Start(ctx context.Context, handle func(Request) (Result, error)) error {
	name, sid, err := prefix()
	if err != nil {
		return err
	}
	// go-winio rejects remote clients. Only this user may access the pipe.
	l, err := winio.ListenPipe(root+name+strconv.Itoa(os.Getpid()), &winio.PipeConfig{
		SecurityDescriptor: "D:P(A;;GA;;;" + sid + ")",
	})
	if err != nil {
		return err
	}
	context.AfterFunc(ctx, func() { l.Close() })
	go func() {
		defer l.Close()
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go serve(ctx, c, handle)
		}
	}()
	return nil
}

func serve(ctx context.Context, c net.Conn, handle func(Request) (Result, error)) {
	defer c.Close()
	stop := context.AfterFunc(ctx, func() { c.Close() })
	defer stop()
	c.SetDeadline(time.Now().Add(timeout))
	var q Request
	if json.NewDecoder(io.LimitReader(c, maxMessage)).Decode(&q) != nil || ctx.Err() != nil {
		return
	}
	var r reply
	err := q.validate()
	if err == nil {
		r.Result, err = handle(q)
	}
	if err != nil {
		r = reply{Error: err.Error(), WrongWorkspace: errors.Is(err, ErrWorkspace)}
	}
	json.NewEncoder(c).Encode(r)
}

// The pipe namespace is shared: verify the peer before sending any user data.
func verify(c net.Conn, pid uint32, sid string) error {
	var actual uint32
	fd := windows.Handle(c.(interface{ Fd() uintptr }).Fd())
	if err := windows.GetNamedPipeServerProcessId(fd, &actual); err != nil {
		return err
	}
	if actual != pid {
		return errors.New("窗口进程不匹配")
	}
	p, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(p)
	var token windows.Token
	if err := windows.OpenProcessToken(p, windows.TOKEN_QUERY, &token); err != nil {
		return err
	}
	defer token.Close()
	user, err := token.GetTokenUser()
	if err != nil {
		return err
	}
	if user.User.Sid.String() != sid {
		return errors.New("窗口用户不匹配")
	}
	return nil
}

func call(name, sid string, pid uint32, q Request) (Result, error) {
	var r reply
	deadline := time.Now().Add(timeout)
	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()
	c, err := winio.DialPipeContext(ctx, root+name+strconv.FormatUint(uint64(pid), 10))
	if err != nil {
		return Result{}, err
	}
	defer c.Close()
	if err := verify(c, pid, sid); err != nil {
		return Result{}, err
	}
	c.SetDeadline(deadline)
	if q.Op == "focus" || q.Op == "open" {
		windows.NewLazySystemDLL("user32.dll").NewProc("AllowSetForegroundWindow").Call(uintptr(pid))
	}
	if err := json.NewEncoder(c).Encode(q); err != nil {
		return Result{}, err
	}
	if err := json.NewDecoder(io.LimitReader(c, maxMessage)).Decode(&r); err != nil {
		return Result{}, err
	}
	if r.WrongWorkspace {
		return Result{}, ErrWorkspace
	}
	if r.Error != "" {
		return Result{}, errors.New(r.Error)
	}
	return r.Result, nil
}

func pids(name string) ([]uint32, error) {
	var data windows.Win32finddata
	pattern, err := windows.UTF16PtrFromString(root + "*")
	if err != nil {
		return nil, err
	}
	h, err := windows.FindFirstFile(pattern, &data)
	if err != nil {
		return nil, err
	}
	defer windows.FindClose(h)
	var ids []uint32
	for {
		if s, ok := strings.CutPrefix(windows.UTF16ToString(data.FileName[:]), name); ok {
			if n, err := strconv.ParseUint(s, 10, 32); err == nil && n > 0 {
				ids = append(ids, uint32(n))
			}
		}
		err = windows.FindNextFile(h, &data)
		if err == windows.ERROR_NO_MORE_FILES {
			slices.Sort(ids)
			return slices.Compact(ids), nil
		}
		if err != nil {
			return nil, err
		}
	}
}

// A successful UI command need not bring the window to the foreground.
func waitForeground(pid uint32) bool {
	deadline := time.Now().Add(150 * time.Millisecond)
	for {
		if hwnd := windows.GetForegroundWindow(); hwnd != 0 {
			var actual uint32
			if tid, _ := windows.GetWindowThreadProcessId(hwnd, &actual); tid != 0 && actual == pid {
				return true
			}
		}
		left := time.Until(deadline)
		if left <= 0 {
			return false
		}
		time.Sleep(min(left, 15*time.Millisecond))
	}
}

func Run(q Request, pid uint32) (any, error) {
	if err := q.validate(); err != nil {
		return nil, err
	}
	name, sid, err := prefix()
	if err != nil {
		return nil, err
	}
	if pid == 0 || q.Op == "windows" {
		ids := []uint32{pid}
		if pid == 0 {
			ids, err = pids(name)
			if err != nil {
				return nil, err
			}
		}
		type probe struct {
			Window
			err error
		}
		results := make([]probe, len(ids))
		var wg sync.WaitGroup
		for i, id := range ids {
			wg.Go(func() {
				r, err := call(name, sid, id, Request{Op: "windows", Dir: q.Dir})
				results[i] = probe{Window{id, r}, err}
			})
		}
		wg.Wait()
		list := make([]Window, 0, len(ids))
		for _, p := range results {
			if errors.Is(p.err, ErrWorkspace) || errors.Is(p.err, os.ErrNotExist) {
				continue
			}
			if p.err != nil {
				return nil, fmt.Errorf("无法确认窗口 pid=%d：%w", p.PID, p.err)
			}
			list = append(list, p.Window)
		}
		if q.Op == "windows" {
			return map[string]any{"windows": list}, nil
		}
		if len(list) == 0 {
			return nil, errors.New("当前工作区没有打开的窗口")
		}
		if len(list) > 1 {
			return nil, errors.New("当前工作区有多个窗口，请指定 pid")
		}
		pid = list[0].PID
	}
	r, err := call(name, sid, pid, q)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("窗口 pid=%d 未打开", pid)
		}
		return nil, fmt.Errorf("窗口 pid=%d：%w", pid, err)
	}
	out := map[string]any{"ok": true, "pid": pid, "id": r.ID, "page": r.Page}
	if q.Op == "focus" || q.Op == "open" {
		out["foreground"] = waitForeground(pid)
	}
	return out, nil
}
