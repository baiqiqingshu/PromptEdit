package main

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"
)

func (a *App) SavePastedImage(base64Data string) (string, error) {
	a.storageMu.Lock()
	defer a.storageMu.Unlock()
	if a.locationErr != nil {
		return "", a.locationErr
	}
	dir := a.location.Dir
	if !filepath.IsAbs(dir) {
		return "", errors.New("存储目录必须是绝对路径")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", err
	}
	defer root.Close()
	info, err := root.Stat("workspace.json")
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("工作区文件不可用")
	}

	const limit = 32 << 20
	if len(base64Data) > base64.StdEncoding.EncodedLen(limit) {
		return "", errors.New("图片不能超过 32 MiB")
	}
	if strings.ContainsAny(base64Data, "\r\n") {
		return "", errors.New("图片必须是纯 Base64 数据")
	}
	data, err := base64.StdEncoding.Strict().DecodeString(base64Data)
	if err != nil {
		return "", errors.New("图片必须是纯 Base64 数据")
	}
	if len(data) > limit {
		return "", errors.New("图片不能超过 32 MiB")
	}
	ext := pastedImageExtension(data)
	if ext == "" {
		return "", errors.New("图片无效或格式不支持")
	}

	if err := root.Mkdir("images", 0700); err != nil && !errors.Is(err, os.ErrExist) {
		return "", err
	}
	info, err = root.Lstat("images")
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", errors.New("images 不是普通目录")
	}
	name := filepath.Join("images", rand.Text()+ext)
	f, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return "", err
	}
	_, writeErr := f.Write(data)
	if err := errors.Join(writeErr, f.Close()); err != nil {
		return "", errors.Join(err, root.Remove(name))
	}
	return filepath.Join(dir, name), nil
}

func pastedImageExtension(data []byte) string {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err == nil && cfg.Width > 0 && cfg.Height > 0 {
		switch format {
		case "png":
			return ".png"
		case "jpeg":
			return ".jpg"
		case "gif":
			return ".gif"
		}
	}

	// BMP and WebP have no standard library decoder. Check the container
	// and image headers rather than trusting a MIME label or magic alone.
	le := binary.LittleEndian
	if len(data) >= 26 && string(data[:2]) == "BM" && int(le.Uint32(data[2:])) == len(data) {
		offset, dib := le.Uint32(data[10:]), le.Uint32(data[14:])
		if offset >= uint32(len(data)) || offset < 26 || dib > offset-14 {
			return ""
		}
		switch dib {
		case 12:
			if le.Uint16(data[18:]) > 0 && le.Uint16(data[20:]) > 0 && le.Uint16(data[22:]) == 1 {
				return ".bmp"
			}
		case 40, 52, 56, 64, 108, 124:
			if int32(le.Uint32(data[18:])) > 0 && le.Uint32(data[22:]) != 0 && le.Uint16(data[26:]) == 1 {
				return ".bmp"
			}
		}
	}
	if len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP" &&
		le.Uint32(data[4:]) == uint32(len(data)-8) && hasWebPFrame(data[12:], true) {
		return ".webp"
	}
	return ""
}

func hasWebPFrame(chunks []byte, allowAnimation bool) bool {
	for len(chunks) >= 8 {
		size := binary.LittleEndian.Uint32(chunks[4:])
		if size > uint32(len(chunks)-8) {
			return false
		}
		frame := chunks[8 : 8+size]
		switch string(chunks[:4]) {
		case "VP8 ":
			return size > 10 && string(frame[3:6]) == "\x9d\x01\x2a"
		case "VP8L":
			return size > 5 && frame[0] == 0x2f && frame[4]&0xe0 == 0
		case "ANMF":
			return allowAnimation && size > 16 && hasWebPFrame(frame[16:], false)
		}
		next := 8 + size + size%2
		if next > uint32(len(chunks)) {
			return false
		}
		chunks = chunks[next:]
	}
	return false
}
