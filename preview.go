//go:build windows

package main

import (
	"encoding/base64"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

func (a *App) PreviewImage(path string) (string, error) {
	path = filepath.FromSlash(path)
	if !previewLocalPath(path) {
		return "", errors.New("仅支持本地盘符下的绝对图片路径")
	}
	ext := strings.ToLower(filepath.Ext(path))
	if ext == ".jpeg" {
		ext = ".jpg"
	}
	var mime string
	switch ext {
	case ".jpg":
		mime = "image/jpeg"
	case ".png", ".gif", ".webp", ".bmp":
		mime = "image/" + ext[1:]
	default:
		return "", errors.New("不支持的图片扩展名")
	}

	// Resolve relative to the drive handle so links cannot escape to a UNC path.
	root, err := os.OpenRoot(path[:3])
	if err != nil {
		return "", err
	}
	defer root.Close()
	f, err := root.Open(path[3:])
	if err != nil {
		return "", err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("只能预览普通文件")
	}
	const limit = 32 << 20
	tooLarge := errors.New("图片不能超过 32 MiB")
	if info.Size() > limit {
		return "", tooLarge
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return "", err
	}
	if len(data) > limit {
		return "", tooLarge
	}
	if pastedImageExtension(data) != ext {
		return "", errors.New("图片无效或内容与扩展名不符")
	}
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}

func previewLocalPath(path string) bool {
	if len(path) < 4 || path[1:3] != `:\` {
		return false
	}
	letter := path[0] | 0x20
	if letter < 'a' || letter > 'z' {
		return false
	}
	rel := path[3:]
	if strings.ContainsAny(rel, ":\x00") || !filepath.IsLocal(rel) {
		return false
	}
	for part := range strings.SplitSeq(rel, `\`) {
		if part == "" || strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") {
			return false
		}
		// Check the stem separately: newer Windows versions allow CON.jpg etc.
		base, _, _ := strings.Cut(part, ".")
		base = strings.ToUpper(strings.TrimRight(base, " "))
		if base != "" && !filepath.IsLocal(base) {
			return false
		}
		switch base {
		case "CLOCK$", "COM0", "LPT0":
			return false
		}
	}
	// Reject redirectors and SUBST aliases before accessing the drive root.
	drive, _ := windows.UTF16PtrFromString(path[:2])
	var target [1024]uint16
	n, err := windows.QueryDosDevice(drive, &target[0], uint32(len(target)))
	if err != nil {
		return false
	}
	device := windows.UTF16ToString(target[:n])
	if !strings.HasPrefix(device, `\Device\HarddiskVolume`) && !strings.HasPrefix(device, `\Device\CdRom`) {
		return false
	}
	root, _ := windows.UTF16PtrFromString(path[:3])
	switch windows.GetDriveType(root) {
	case windows.DRIVE_FIXED, windows.DRIVE_REMOVABLE, windows.DRIVE_CDROM, windows.DRIVE_RAMDISK:
		return true
	}
	return false
}
