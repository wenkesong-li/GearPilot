//go:build gui && windows

package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const updateReady = 0x8002

type updateStatus struct {
	Stage    string `json:"stage"`
	Format   string `json:"format"`
	Latest   string `json:"latest"`
	Notes    string `json:"notes"`
	Error    string `json:"error"`
	Total    int64  `json:"total"`
	Received int64  `json:"received"`
}

// 只将进度与纯文本交给 WebView。安装路径、包内容和校验值均由宿主管理。
type updateManager struct {
	mu        sync.Mutex
	state     updateStatus
	offer     updateOffer
	payload   []byte
	cancel    context.CancelFunc
	handedOff bool
}

func installFormat(exe string) string {
	key, err := registry.OpenKey(registry.CURRENT_USER, prefsPath, registry.QUERY_VALUE)
	if err != nil {
		return "zip"
	}
	defer key.Close()
	installed, _, _ := key.GetIntegerValue("Installed")
	dir, _, _ := key.GetStringValue("InstallDir")
	if dir == "" {
		root, err := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0)
		if err != nil {
			return "zip"
		}
		dir = filepath.Join(root, "Programs", "MouseControl")
	}
	// 同一用户可能同时保留免安装副本，不能只看注册表。
	if installed == 1 && strings.EqualFold(filepath.Clean(exe), filepath.Join(dir, "MouseControl.exe")) {
		return "msi"
	}
	return "zip"
}

func (m *updateManager) close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cancel != nil {
		m.cancel()
	}
	m.payload = nil
}

func (m *updateManager) installing() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.state.Stage == "installing"
}

func (w *desktopWindow) updateCommand(action string) (updateStatus, error) {
	m := &w.updates
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.state.Stage == "" {
		exe, err := os.Executable()
		if err != nil {
			return m.state, errors.New("无法确定当前程序位置")
		}
		m.state = updateStatus{Stage: "idle", Format: installFormat(exe)}
	}
	if action == "updateStatus" {
		return m.state, nil
	}
	if action == "cancelUpdate" && m.cancel != nil {
		m.cancel()
		return m.state, nil
	}
	if m.cancel != nil || m.state.Stage == "installing" {
		return m.state, errors.New("已有更新任务正在运行")
	}
	switch action {
	case "checkUpdate":
		ctx, cancel := context.WithCancel(context.Background())
		m.cancel = cancel
		m.state = updateStatus{Stage: "checking", Format: m.state.Format}
		m.offer, m.payload = updateOffer{}, nil
		go m.check(ctx, m.state.Format)
	case "downloadUpdate":
		if m.state.Stage != "available" || m.offer.Package.Name == "" {
			return m.state, errors.New("请先检查更新")
		}
		ctx, cancel := context.WithCancel(context.Background())
		m.cancel = cancel
		m.state.Stage, m.state.Error, m.state.Received = "downloading", "", 0
		go m.download(ctx, m.offer)
	case "installUpdate":
		if m.state.Stage != "ready" || len(m.payload) == 0 {
			return m.state, errors.New("请先下载并校验安装包")
		}
		if w.busy.Load() {
			return m.state, errors.New("正在读取或修改鼠标，请稍后再安装")
		}
		m.state.Stage, m.state.Error = "installing", ""
		go m.handoff(w.hwnd, m.offer, m.payload)
	default:
		return m.state, errors.New("此更新任务已结束")
	}
	return m.state, nil
}

func (m *updateManager) check(ctx context.Context, format string) {
	offer, err := checkRelease(ctx, updateClient(), version, format)
	m.mu.Lock()
	defer m.mu.Unlock()
	defer m.cancel()
	m.cancel = nil
	switch {
	case ctx.Err() != nil:
		m.state.Stage = "idle"
	case err != nil:
		m.state.Stage, m.state.Error = "error", err.Error()
	default:
		m.offer = offer
		m.state.Latest, m.state.Notes, m.state.Total = offer.Version, offer.Notes, offer.Package.Size
		m.state.Stage = "current"
		if offer.Package.Name != "" {
			m.state.Stage = "available"
		}
	}
}

func (m *updateManager) download(ctx context.Context, offer updateOffer) {
	data, err := downloadRelease(ctx, updateClient(), offer, func(n int64) {
		m.mu.Lock()
		m.state.Received = n
		m.mu.Unlock()
	})
	m.mu.Lock()
	defer m.mu.Unlock()
	defer m.cancel()
	m.cancel = nil
	m.state.Stage = "available"
	switch {
	case ctx.Err() != nil:
		m.state.Received = 0
	case err != nil:
		m.state.Error = err.Error()
	default:
		m.payload = data
		m.state.Stage = "ready"
	}
}

func (m *updateManager) handoff(hwnd uintptr, offer updateOffer, data []byte) {
	if err := startUpdateHelper(offer, data); err != nil {
		m.mu.Lock()
		m.state.Stage, m.state.Error = "ready", err.Error()
		m.mu.Unlock()
		return
	}
	m.mu.Lock()
	m.handedOff = true
	m.mu.Unlock()
	desktopUser32.NewProc("PostMessageW").Call(hwnd, updateReady, 0, 0)
}

func (w *desktopWindow) finishHandoff() {
	w.updates.mu.Lock()
	defer w.updates.mu.Unlock()
	if w.updates.handedOff {
		w.exit()
	}
}
