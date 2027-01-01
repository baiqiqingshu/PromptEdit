package main

import (
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

// PastedFilePaths reads Explorer's CF_HDROP list. WebView only exposes names
// for clipboard files and cannot distinguish a directory from an empty file.
func (a *App) PastedFilePaths() []string {
	const cfHDrop = 15
	user := windows.NewLazySystemDLL("user32.dll")
	open := user.NewProc("OpenClipboard")
	closeClipboard := user.NewProc("CloseClipboard")
	get := user.NewProc("GetClipboardData")
	query := windows.NewLazySystemDLL("shell32.dll").NewProc("DragQueryFileW")

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if ok, _, _ := open.Call(0); ok == 0 {
		return nil
	}
	defer closeClipboard.Call()
	drop, _, _ := get.Call(cfHDrop)
	if drop == 0 {
		return nil
	}
	count, _, _ := query.Call(drop, 0xffffffff, 0, 0)
	var paths []string
	for i := uintptr(0); i < count; i++ {
		size, _, _ := query.Call(drop, i, 0, 0)
		if size == 0 {
			continue
		}
		buf := make([]uint16, size+1)
		if n, _, _ := query.Call(drop, i, uintptr(unsafe.Pointer(&buf[0])), size+1); n == size {
			paths = append(paths, windows.UTF16ToString(buf))
		}
	}
	return paths
}
