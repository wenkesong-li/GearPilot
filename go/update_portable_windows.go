//go:build gui && windows

package main

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var portableFiles = []string{"GUI_USAGE.txt", "THIRD_PARTY_NOTICES.txt", "GearPilot.exe"}

func portableContents(data []byte, v string) (map[string][]byte, error) {
	invalid := errors.New("免安装包内容不符合预期")
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil || len(z.File) != len(portableFiles) {
		return nil, invalid
	}
	files := map[string][]byte{}
	product := releaseProduct(v)
	left := int64(maxUpdateSize)
	for _, f := range z.File {
		name, ok := strings.CutPrefix(f.Name, product+"-"+v+"/")
		if name == product+".exe" {
			name = "GearPilot.exe"
		} else if name == "GearPilot.exe" {
			return nil, invalid
		}
		if !ok || !f.Mode().IsRegular() || f.UncompressedSize64 > uint64(left) || files[name] != nil {
			return nil, invalid
		}
		allowed := false
		for _, expected := range portableFiles {
			if name == expected {
				allowed = true
			}
		}
		if !allowed {
			return nil, invalid
		}
		reader, err := f.Open()
		if err != nil {
			return nil, invalid
		}
		content, err := io.ReadAll(io.LimitReader(reader, left+1))
		reader.Close()
		if err != nil || len(content) == 0 || int64(len(content)) > left {
			return nil, invalid
		}
		left -= int64(len(content))
		files[name] = content
	}
	if !bytes.HasPrefix(files["GearPilot.exe"], []byte("MZ")) {
		return nil, invalid
	}
	return files, nil
}

// 先在同一卷准备完整文件，再逐一替换。失败时按相反顺序恢复。
// 除已知的随包文件外，不移动、删除用户目录里的任何其他文件。
func replacePortable(exe string, files map[string][]byte, launch func(string) error) (result error) {
	dir := filepath.Dir(exe)
	temp, err := os.MkdirTemp(dir, ".mouse-update-")
	if err != nil {
		return errors.New("免安装目录不可写，请解压到可写目录后重试")
	}
	var moved, changed []string
	defer func() {
		if result != nil {
			var rollback error
			for i := len(changed) - 1; i >= 0; i-- {
				if e := os.Remove(filepath.Join(dir, changed[i])); e != nil && !os.IsNotExist(e) {
					rollback = errors.Join(rollback, e)
				}
			}
			for i := len(moved) - 1; i >= 0; i-- {
				name := moved[i]
				if e := os.Rename(filepath.Join(temp, name+".old"), filepath.Join(dir, name)); e != nil {
					rollback = errors.Join(rollback, e)
				}
			}
			if rollback != nil {
				result = fmt.Errorf("无法自动恢复，原文件保存在 %s", temp)
				return
			}
		}
		os.RemoveAll(temp)
	}()
	var targets []string
	for _, name := range portableFiles {
		target := name
		if name == "GearPilot.exe" {
			target = filepath.Base(exe)
		}
		st, err := os.Lstat(filepath.Join(dir, target))
		if err == nil && !st.Mode().IsRegular() {
			return errors.New("目标不是普通文件")
		}
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		// 独立 EXE 可能放在含有其他程序说明文件的目录中。
		if err == nil && name != "GearPilot.exe" {
			if st.Size() > maxUpdateSize {
				continue
			}
			previous, readErr := os.ReadFile(filepath.Join(dir, target))
			if readErr != nil {
				return readErr
			}
			if !bytes.HasPrefix(previous, []byte("GearPilot ")) && !bytes.HasPrefix(previous, []byte("Mouse Control ")) && !bytes.HasPrefix(previous, []byte("鼠标工具 ")) {
				continue
			}
		}
		if err := os.WriteFile(filepath.Join(temp, target), files[name], 0600); err != nil {
			return err
		}
		targets = append(targets, target)
	}
	for _, name := range targets {
		path := filepath.Join(dir, name)
		if err := os.Rename(path, filepath.Join(temp, name+".old")); err == nil {
			moved = append(moved, name)
		} else if !os.IsNotExist(err) {
			return err
		}
		if err := os.Rename(filepath.Join(temp, name), path); err != nil {
			return err
		}
		changed = append(changed, name)
	}
	return launch(exe)
}
