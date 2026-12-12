//go:build gui && windows

package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

func updateCache() (string, error) {
	root, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "MouseControl", "updates"), nil
}

// Windows 会锁住正在执行的文件。下次启动仅删除由本程序创建的更新副本。
func cleanupHelpers() {
	root, err := updateCache()
	if err != nil {
		return
	}
	entries, _ := os.ReadDir(root)
	for _, entry := range entries {
		if !entry.IsDir() || entry.Type()&os.ModeSymlink != 0 || !strings.HasPrefix(entry.Name(), "apply-") {
			continue
		}
		dir := filepath.Join(root, entry.Name())
		info, err := entry.Info()
		if err != nil || time.Since(info.ModTime()) < time.Minute {
			continue
		}
		os.Remove(filepath.Join(dir, "apply.exe"))
		os.Remove(dir)
	}
}

func startUpdateHelper(o updateOffer, data []byte) error {
	errStart := errors.New("无法准备更新，请检查磁盘空间和目录权限，或从发布页手动下载")
	if "sha256:"+checksum(data) != o.Package.Digest {
		return errors.New("安装前校验失败，请重新下载")
	}
	root, err := updateCache()
	if err != nil || os.MkdirAll(root, 0700) != nil {
		return errStart
	}
	dir, err := os.MkdirTemp(root, "apply-")
	if err != nil {
		return errStart
	}
	helper := filepath.Join(dir, "apply.exe")
	exe, err := os.Executable()
	if err != nil {
		return errStart
	}
	self, err := os.ReadFile(exe)
	if err != nil || os.WriteFile(helper, self, 0700) != nil {
		return errStart
	}
	// 不从命令行、网页或磁盘清单接收任意安装路径和执行指令。
	cmd := exec.Command(helper, "--apply-update")
	cmd.Dir = dir
	cmd.Stdin = io.MultiReader(strings.NewReader(o.Version+"\n"+o.Package.Digest+"\n"), bytes.NewReader(data))
	pipe, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		return errStart
	}
	ready := make(chan bool, 1)
	go func() {
		var ack [1]byte
		_, err := io.ReadFull(pipe, ack[:])
		ready <- err == nil && ack[0] == '1'
	}()
	select {
	case ok := <-ready:
		if ok {
			go cmd.Wait()
			return nil
		}
	case <-time.After(30 * time.Second):
		cmd.Process.Kill()
	}
	cmd.Wait()
	os.Remove(helper)
	os.Remove(dir)
	return errors.New("更新程序未能确认安装包，当前版本未更改。请从发布页手动下载")
}

func parentImage(h windows.Handle) (string, error) {
	path := make([]uint16, 32768)
	size := uint32(len(path))
	r, _, err := kernel32.NewProc("QueryFullProcessImageNameW").Call(uintptr(h), 0, uintptr(unsafe.Pointer(&path[0])), uintptr(unsafe.Pointer(&size)))
	if r == 0 {
		return "", err
	}
	return windows.UTF16ToString(path[:size]), nil
}

func launchUpdated(exe string) error {
	cmd := exec.Command(exe)
	cmd.Dir = filepath.Dir(exe)
	if err := cmd.Start(); err != nil {
		return err
	}
	_ = cmd.Process.Release()
	return nil
}

func runUpdateHelper() {
	parent, err := windows.OpenProcess(windows.SYNCHRONIZE|windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(os.Getppid()))
	if err != nil {
		return
	}
	defer windows.CloseHandle(parent)
	target, err := parentImage(parent)
	if err != nil {
		return
	}
	self, err := os.Executable()
	if err != nil {
		return
	}
	root, err := updateCache()
	if err != nil || !strings.EqualFold(filepath.Dir(filepath.Dir(self)), root) || !strings.HasPrefix(filepath.Base(filepath.Dir(self)), "apply-") || filepath.Base(self) != "apply.exe" {
		return
	}
	// 只允许与当前副本完全一致的父程序启动更新，目标固定为父进程所在位置。
	original, err := os.ReadFile(target)
	if err != nil {
		return
	}
	helper, err := os.ReadFile(self)
	if err != nil || !bytes.Equal(original, helper) {
		return
	}
	input := bufio.NewReader(os.Stdin)
	v, err := input.ReadSlice('\n')
	if err != nil {
		return
	}
	latest := strings.TrimSpace(string(v))
	if newer, err := compareVersion(latest, version); err != nil || !newer {
		return
	}
	digest, err := input.ReadSlice('\n')
	if err != nil {
		return
	}
	expected := strings.TrimSpace(string(digest))
	data, err := io.ReadAll(io.LimitReader(input, maxUpdateSize+1))
	if err != nil || len(data) > maxUpdateSize || "sha256:"+checksum(data) != expected {
		return
	}
	var apply func() error
	if installFormat(target) == "msi" {
		if !bytes.HasPrefix(data, []byte{0xd0, 0xcf, 0x11, 0xe0, 0xa1, 0xb1, 0x1a, 0xe1}) {
			return
		}
		system, err := windows.GetSystemDirectory()
		if err != nil {
			return
		}
		msi := filepath.Join(filepath.Dir(self), "MouseControl.msi")
		if os.WriteFile(msi, data, 0600) != nil {
			return
		}
		defer os.Remove(msi)
		apply = func() error {
			content, err := os.ReadFile(msi)
			if err != nil || "sha256:"+checksum(content) != expected {
				return errors.New("安装包发生变化")
			}
			cmd := exec.Command(filepath.Join(system, "msiexec.exe"), "/i", msi, "/passive", "/norestart")
			if err := cmd.Run(); err != nil && (cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 3010) {
				return fmt.Errorf("Windows Installer 安装失败（%v）", err)
			}
			return launchUpdated(target)
		}
	} else {
		files, err := portableContents(data, latest)
		if err != nil {
			return
		}
		apply = func() error { return replacePortable(target, files, launchUpdated) }
	}
	if _, err := os.Stdout.Write([]byte{'1'}); err != nil {
		return
	}
	if state, err := windows.WaitForSingleObject(parent, 60000); err != nil || state != windows.WAIT_OBJECT_0 {
		return
	}
	now, err := os.ReadFile(target)
	if err != nil || !bytes.Equal(now, original) {
		return
	}
	if err := apply(); err != nil {
		message := "更新未完成，请检查程序目录或使用发布页手动更新。\n\n" + err.Error()
		desktopUser32.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(desktopText(message))), uintptr(unsafe.Pointer(desktopText("Mouse Control · 更新"))), 0x30)
		launchUpdated(target)
	}
}
