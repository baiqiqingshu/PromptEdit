//go:build windows

package main

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/sys/windows"
)

//go:embed frontend/src/previewTypes.json
var previewTypesJSON []byte

var previewTextTypes map[string]string

func init() {
	if err := json.Unmarshal(previewTypesJSON, &previewTextTypes); err != nil {
		panic(err)
	}
}

func (a *App) OpenDirectory(dir string) error {
	dir = filepath.FromSlash(dir)
	if len(dir) > 3 {
		dir = dir[:3] + strings.TrimRight(dir[3:], `\`)
	}
	if !localDrivePath(dir) {
		return errors.New("请选择本地盘符下的绝对目录")
	}
	// As with previews, prevent links from escaping the validated drive.
	root, err := os.OpenRoot(dir[:3])
	if err != nil {
		return err
	}
	defer root.Close()
	info, err := root.Stat(filepath.Clean(dir[3:]))
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return errors.New("指定路径不是目录")
	}
	return openExplorer(dir)
}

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

	data, err := readPreviewFile(path, 32<<20, errors.New("图片不能超过 32 MiB"))
	if err != nil {
		return "", err
	}
	if pastedImageExtension(data) != ext {
		return "", errors.New("图片无效或内容与扩展名不符")
	}
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}

func (a *App) PreviewText(path string) (string, error) {
	path = filepath.FromSlash(path)
	if !previewLocalPath(path) {
		return "", errors.New("仅支持本地盘符下的绝对文本文件路径")
	}
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))
	if _, ok := previewTextTypes[ext]; !ok {
		return "", errors.New("不支持的文本文件扩展名")
	}
	data, err := readPreviewFile(path, 2<<20, errors.New("文本文件不能超过 2 MiB"))
	if err != nil {
		return "", err
	}
	return decodePreviewText(data)
}

// The caller must validate path with previewLocalPath first.
func readPreviewFile(path string, limit int64, tooLarge error) ([]byte, error) {
	// Resolve relative to the drive handle so links cannot escape to a UNC path.
	root, err := os.OpenRoot(path[:3])
	if err != nil {
		return nil, errors.New("无法访问本地磁盘")
	}
	defer root.Close()
	f, err := root.Open(path[3:])
	if err != nil {
		return nil, errors.New("无法打开文件，请检查文件是否存在及访问权限")
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, errors.New("无法获取文件信息")
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("只能预览普通文件")
	}
	if info.Size() > limit {
		return nil, tooLarge
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, errors.New("读取文件失败，请稍后重试")
	}
	if int64(len(data)) > limit {
		return nil, tooLarge
	}
	return data, nil
}

func decodePreviewText(data []byte) (string, error) {
	invalid := errors.New("文本编码无效，仅支持 UTF-8 或带 BOM 的 UTF-16")
	var text string
	if bytes.HasPrefix(data, []byte{0xff, 0xfe}) || bytes.HasPrefix(data, []byte{0xfe, 0xff}) {
		if len(data)%2 != 0 {
			return "", invalid
		}
		var order binary.ByteOrder = binary.LittleEndian
		if data[0] == 0xfe {
			order = binary.BigEndian
		}
		var out strings.Builder
		for i := 2; i < len(data); i += 2 {
			r := rune(order.Uint16(data[i:]))
			if utf16.IsSurrogate(r) {
				i += 2
				if i >= len(data) {
					return "", invalid
				}
				r = utf16.DecodeRune(r, rune(order.Uint16(data[i:])))
				if r == utf8.RuneError {
					return "", invalid
				}
			}
			out.WriteRune(r)
		}
		text = out.String()
	} else {
		data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
		if !utf8.Valid(data) {
			return "", invalid
		}
		text = string(data)
	}
	for _, r := range text {
		if unicode.IsControl(r) && r != '\t' && r != '\n' && r != '\r' {
			return "", errors.New("文件包含二进制内容，无法作为文本预览")
		}
	}
	return text, nil
}

func previewLocalPath(path string) bool {
	return len(path) >= 4 && localDrivePath(path)
}

func localDrivePath(path string) bool {
	if len(path) < 3 || path[1:3] != `:\` {
		return false
	}
	letter := path[0] | 0x20
	if letter < 'a' || letter > 'z' {
		return false
	}
	if len(path) > 3 && !validDriveRelativePath(path[3:]) {
		return false
	}
	return localDriveRoot(path[:3])
}

func validDriveRelativePath(rel string) bool {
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
	return true
}

// Reject redirectors and SUBST aliases before accessing the drive root.
func localDriveRoot(path string) bool {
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
