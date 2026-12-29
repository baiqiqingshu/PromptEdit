package store

import (
	"archive/zip"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func validateBackupDir(dir, destination string) error {
	if !filepath.IsAbs(dir) || !filepath.IsAbs(destination) {
		return errors.New("工作区和备份目录必须是绝对路径")
	}
	workspace, err := os.Stat(dir)
	if err != nil {
		return err
	}
	if !workspace.IsDir() {
		return errors.New("工作区路径不是目录")
	}
	images, err := os.Stat(filepath.Join(dir, "images"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	// Check both the requested path and the resolved ancestors before creating
	// anything, including when images itself does not exist yet.
	destination = filepath.Clean(destination)
	existing, firstMissing := destination, ""
	for {
		info, err := os.Stat(existing)
		if err == nil {
			if !info.IsDir() {
				return errors.New("备份路径不是目录")
			}
			break
		}
		parent := filepath.Dir(existing)
		if !errors.Is(err, os.ErrNotExist) || parent == existing {
			return err
		}
		firstMissing, existing = filepath.Base(existing), parent
	}
	resolved, err := filepath.EvalSymlinks(existing)
	if err != nil {
		return err
	}
	for _, start := range []string{existing, resolved} {
		child := firstMissing
		for path := start; ; path = filepath.Dir(path) {
			info, err := os.Stat(path)
			if err != nil {
				return err
			}
			atWorkspace := os.SameFile(workspace, info)
			if atWorkspace && child == "" {
				return errors.New("备份目录不能与工作区相同")
			}
			if (images != nil && os.SameFile(images, info)) ||
				(atWorkspace && strings.EqualFold(child, "images")) {
				return errors.New("备份目录不能位于 images 内")
			}
			if filepath.Dir(path) == path {
				break
			}
			child = filepath.Base(path)
		}
		if existing == resolved {
			break
		}
	}
	return os.MkdirAll(destination, 0700)
}

func backupSnapshot(dir string) ([]byte, error) {
	release, err := lockWorkspace(dir)
	if err != nil {
		return nil, err
	}
	defer release()
	path := filepath.Join(dir, "workspace.json")
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("workspace.json 不是普通文件")
	}
	return readWorkspace(path, &State{})
}

func writeBackup(dir, destination string) (string, error) {
	if err := validateBackupDir(dir, destination); err != nil {
		return "", err
	}
	data, err := backupSnapshot(dir)
	if err != nil {
		return "", err
	}
	stamp := time.Now().Format("20060102-150405.000000000")
	f, err := os.CreateTemp(filepath.Clean(destination), "PromptTree-"+stamp+"-*.tmp")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name())
	z := zip.NewWriter(f)
	entry, err := z.Create("workspace.json")
	if err == nil {
		_, err = entry.Write(data)
	}
	if err == nil {
		err = archiveImages(z, dir)
	}
	err = errors.Join(err, z.Close())
	if err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return "", err
	}

	// Keep CreateTemp's random suffix and publish in the same directory.
	path := strings.TrimSuffix(f.Name(), ".tmp") + ".zip"
	if _, err := os.Lstat(path); err == nil {
		return "", &os.PathError{Op: "rename", Path: path, Err: os.ErrExist}
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	if err := os.Rename(f.Name(), path); err != nil {
		return "", err
	}
	return path, nil
}

func archiveImages(z *zip.Writer, dir string) error {
	path := filepath.Join(dir, "images")
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return nil
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return err
	}
	defer root.Close()
	current, err := root.Stat(".")
	if err != nil {
		return err
	}
	if !os.SameFile(info, current) {
		return errors.New("备份期间 images 目录发生变化")
	}
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "~") {
			continue
		}
		switch strings.ToLower(filepath.Ext(name)) {
		case ".png", ".jpg", ".jpeg", ".gif", ".bmp", ".webp":
		default:
			continue
		}
		info, err := root.Lstat(name)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			continue
		}
		if err := archiveImage(z, root, info); err != nil {
			return err
		}
	}
	return nil
}

func archiveImage(z *zip.Writer, root *os.Root, info os.FileInfo) error {
	f, err := root.Open(info.Name())
	if err != nil {
		return err
	}
	defer f.Close()
	current, err := f.Stat()
	if err != nil {
		return err
	}
	if !os.SameFile(info, current) {
		return errors.New("备份期间图片发生变化")
	}
	entry, err := z.CreateHeader(&zip.FileHeader{Name: "images/" + info.Name(), Method: zip.Store})
	if err != nil {
		return err
	}
	_, err = io.Copy(entry, f)
	return err
}
