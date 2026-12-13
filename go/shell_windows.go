//go:build gui && windows

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	trayMessage  = 0x8001
	refreshTimer = 3
	prefsPath    = `Software\MouseControl`
)

type desktopShell struct {
	wakePending                                 bool
	background                                  bool
	waiting                                     *desktopRequest
	waitingSince                                time.Time
	prefs                                       preferences
	monitor                                     batteryMonitor
	extraTray                                   uint32
	strip                                       taskbarStrip
	ready, added, exiting, removed              bool
	icon, number, taskbarCreated, buttonCreated uintptr
	taskbar                                     unsafe.Pointer
}

func readPreferences() preferences {
	p := defaultPreferences()
	if k, err := registry.OpenKey(registry.CURRENT_USER, prefsPath, registry.QUERY_VALUE); err == nil {
		defer k.Close()
		s, _, _ := k.GetStringValue("Settings")
		if json.Unmarshal([]byte(s), &p) != nil || !p.valid() {
			p = defaultPreferences()
		}
	}
	p.Startup = false
	if path, err := startupLink(); err == nil {
		_, err = os.Stat(path)
		p.Startup = err == nil
	}
	return p
}

func savePreferences(p preferences) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, prefsPath, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	old := readPreferences()
	data, _ := json.Marshal(p)
	if err = k.SetStringValue("Settings", string(data)); err != nil || old.Startup == p.Startup {
		return err
	}
	if err = setStartup(p.Startup); err != nil {
		data, _ = json.Marshal(old)
		k.SetStringValue("Settings", string(data))
	}
	return err
}

func startupLink() (string, error) {
	dir, err := windows.KnownFolderPath(windows.FOLDERID_Startup, 0)
	return filepath.Join(dir, "GearPilot.lnk"), err
}

func setStartup(enable bool) error {
	path, err := startupLink()
	if err != nil {
		return err
	}
	if !enable {
		return os.Remove(path)
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return writeShortcut(path, exe)
}

// IShellLinkW 和 IPersistFile 在窗口的 STA 线程使用。
func writeShortcut(path, exe string) error {
	cls := guid{0x21401, 0, 0, [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
	iid := guid{0x214f9, 0, 0, [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
	persist := guid{0x10b, 0, 0, [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
	var link, file unsafe.Pointer
	hr, _, _ := systemDLL("ole32.dll").NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&cls)), 0, 1, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&link)))
	if err := desktopHRESULT("创建启动项", hr); err != nil {
		return err
	}
	defer desktopCOM(link, 2)
	if err := desktopHRESULT("设置程序路径", desktopCOM(link, 20, uintptr(unsafe.Pointer(desktopText(exe))))); err != nil {
		return err
	}
	if err := desktopHRESULT("设置启动参数", desktopCOM(link, 11, uintptr(unsafe.Pointer(desktopText("--tray"))))); err != nil {
		return err
	}
	if err := desktopHRESULT("获取快捷方式", desktopCOM(link, 0, uintptr(unsafe.Pointer(&persist)), uintptr(unsafe.Pointer(&file)))); err != nil {
		return err
	}
	defer desktopCOM(file, 2)
	return desktopHRESULT("保存启动项", desktopCOM(file, 6, uintptr(unsafe.Pointer(desktopText(path))), 1))
}

func restoreWindow(hwnd uintptr) {
	if r, _, _ := desktopUser32.NewProc("IsIconic").Call(hwnd); r != 0 {
		desktopUser32.NewProc("ShowWindow").Call(hwnd, 9)
	} else {
		desktopUser32.NewProc("ShowWindow").Call(hwnd, 5)
	}
	desktopUser32.NewProc("SetForegroundWindow").Call(hwnd)
}

func (w *desktopWindow) initShell() {
	s := &w.shell
	s.prefs = readPreferences()
	s.taskbarCreated, _, _ = desktopUser32.NewProc("RegisterWindowMessageW").Call(uintptr(unsafe.Pointer(desktopText("TaskbarCreated"))))
	s.buttonCreated, _, _ = desktopUser32.NewProc("RegisterWindowMessageW").Call(uintptr(unsafe.Pointer(desktopText("TaskbarButtonCreated"))))
	s.ready = true
	w.renderBattery()
	w.scheduleRefresh(refreshNormal)
}
func (w *desktopWindow) releaseShell() {
	s := &w.shell
	s.ready = false
	desktopUser32.NewProc("KillTimer").Call(w.hwnd, refreshTimer)
	w.stopStrip()
	w.syncExtraTray(nil)
	w.updates.close()
	if s.added {
		w.notify(2, &notifyData{})
	}
	if s.taskbar != nil {
		desktopCOM(s.taskbar, 2)
	}
	if s.number != 0 {
		desktopUser32.NewProc("DestroyIcon").Call(s.number)
	}
}

func (w *desktopWindow) shellRequest(r desktopRequest) bool {
	reply := desktopReply{ID: r.ID, Result: true}
	s := &w.shell
	switch r.Action {
	case "updateStatus", "checkUpdate", "downloadUpdate", "cancelUpdate", "installUpdate":
		result, err := w.updateCommand(r.Action)
		if err != nil {
			reply.Error = err.Error()
		} else {
			reply.Result = result
		}
	case "openAuthor", "openRepository", "openReleases":
		homepage := map[string]string{
			"openAuthor":     authorURL,
			"openRepository": repositoryURL,
			"openReleases":   releasesURL,
		}[r.Action]
		if err := windows.ShellExecute(windows.Handle(w.hwnd), desktopText("open"), desktopText(homepage), nil, nil, windows.SW_SHOWNORMAL); err != nil {
			reply.Error = fmt.Sprintf("无法打开 GitHub 页面：%v", err)
		}
	case "preferences":
		reply.Result = s.prefs
	case "savePreferences":
		if err := savePreferences(*r.Preferences); err != nil {
			reply.Error = fmt.Sprintf("无法保存设置：%v", err)
		} else {
			previous := s.prefs.Refresh
			s.prefs = *r.Preferences
			if previous != s.prefs.Refresh {
				s.wakePending = false
				if s.prefs.Refresh {
					w.refreshSoon()
				} else {
					w.scheduleRefresh(refreshNormal)
				}
			}
			w.renderBattery()
		}
	case "monitor":
		s.monitor.selectDevice(r.DeviceID)
		if s.prefs.Refresh && !s.wakePending && s.monitor.refreshDelay() == refreshRetry {
			w.scheduleRefresh(refreshRetry)
		}
		w.renderBattery()
	case "minimize":
		w.minimize()
	case "hide":
		w.hide()
	case "exit":
		w.exit()
	default:
		return false
	}
	w.deliver(reply)
	return true
}

func (w *desktopWindow) trackResult(reply *desktopReply) {
	m := &w.shell.monitor
	if reply.Error != "" {
		m.update(nil)
	} else {
		switch v := reply.Result.(type) {
		case guiSnapshot:
			v.Resolved = m.update(v.Devices)
			reply.Result = v
		case guiMutation:
			for i, d := range m.devices {
				if d.ID == v.Device.ID {
					m.devices[i] = v.Device
				}
			}
		default:
			return
		}
	}
	if w.shell.ready {
		if w.shell.prefs.Refresh && !w.shell.wakePending {
			w.scheduleRefresh(m.refreshDelay())
		}
		w.renderBattery()
	}
}

func (w *desktopWindow) minimize() {
	if !w.shell.prefs.Taskbar && w.shell.added {
		w.hide()
		return
	}
	desktopUser32.NewProc("ShowWindow").Call(w.hwnd, 6)
	w.renderBattery()
}

func (w *desktopWindow) hide() {
	s := &w.shell
	if s.prefs.Tray && !s.added {
		w.renderBattery()
	}
	// Windows 的原生角标与进度条必须绑定一个任务栏按钮。
	// SW_SHOWMINNOACTIVE 收起窗口并保留按钮，登录启动时也不抢焦点。
	if s.prefs.keepButton(s.added) {
		desktopUser32.NewProc("ShowWindow").Call(w.hwnd, 7)
		w.renderBattery()
	} else {
		desktopUser32.NewProc("ShowWindow").Call(w.hwnd, 0)
	}
}
func (w *desktopWindow) exit() {
	w.shell.exiting = true
	desktopUser32.NewProc("PostMessageW").Call(w.hwnd, 0x10, 0, 0)
}
func (w *desktopWindow) shellEvent(msg uint32, wp, lp uintptr) bool {
	s := &w.shell
	if w.closing.Load() {
		return false
	}
	switch {
	case msg == stripReady:
		w.applyStrip()
	case msg == 0x113 && wp == stripTimer:
		w.probeStrip()
	case msg == updateReady:
		w.finishHandoff()
	case msg == 0x10 && !s.exiting:
		if w.updates.installing() {
			return true
		}
		switch s.prefs.Close {
		case "exit":
			return false
		case "minimize":
			w.minimize()
		case "tray":
			w.hide()
		default:
			if !w.boundary.Trusted() || w.view.Eval("window.dispatchEvent(new Event('mouse:close'))") != nil {
				return false
			}
		}
	case msg == trayMessage:
		switch lp {
		case 0x202:
			restoreWindow(w.hwnd)
		case 0x205:
			w.trayMenu()
		}
	case msg == 0x113 && wp == refreshTimer:
		if s.prefs.Tray && !s.added {
			w.renderBattery()
		}
		w.pollDevices()
	case msg == 0x218 && (wp == 0x12 || wp == 7): // WM_POWERBROADCAST，系统恢复
		w.refreshSoon()
		return false
	case msg == 0x219 && (wp == 7 || wp == 0x8000 || wp == 0x8004): // WM_DEVICECHANGE
		w.refreshSoon()
		return false
	case msg != 0 && uintptr(msg) == s.taskbarCreated:
		s.added, s.removed, s.extraTray = false, false, 0
		w.renderBattery()
		if s.prefs.Tray && !s.added {
			restoreWindow(w.hwnd)
		}
	case msg != 0 && uintptr(msg) == s.buttonCreated:
		s.removed = false
		w.renderBattery()
	default:
		return false
	}
	return true
}
func (w *desktopWindow) trayMenu() {
	menu, _, _ := desktopUser32.NewProc("CreatePopupMenu").Call()
	if menu == 0 {
		return
	}
	defer desktopUser32.NewProc("DestroyMenu").Call(menu)
	for i, label := range []string{"打开 GearPilot", "退出"} {
		desktopUser32.NewProc("AppendMenuW").Call(menu, 0, uintptr(i+1), uintptr(unsafe.Pointer(desktopText(label))))
	}
	var pos [2]int32
	desktopUser32.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&pos)))
	desktopUser32.NewProc("SetForegroundWindow").Call(w.hwnd)
	choice, _, _ := desktopUser32.NewProc("TrackPopupMenu").Call(menu, 0x102, uintptr(pos[0]), uintptr(pos[1]), 0, w.hwnd, 0)
	desktopUser32.NewProc("PostMessageW").Call(w.hwnd, 0, 0, 0)
	if choice == 1 {
		restoreWindow(w.hwnd)
	} else if choice == 2 {
		w.exit()
	}
}

// 在窗口线程安排下一次扫描。即使关闭自动读取，仍保留托盘故障恢复定时器。
func (w *desktopWindow) scheduleRefresh(delay time.Duration) {
	desktopUser32.NewProc("SetTimer").Call(w.hwnd, refreshTimer, uintptr(delay.Milliseconds()), 0)
}

func (w *desktopWindow) refreshSoon() {
	s := &w.shell
	if !s.prefs.Refresh || s.wakePending {
		return
	}
	s.wakePending = true
	w.scheduleRefresh(refreshWakeDelay)
}

func (w *desktopWindow) pollDevices() {
	s := &w.shell
	if !s.prefs.Refresh || s.exiting || w.closing.Load() {
		return
	}
	if w.initializing || w.busy.Load() || w.updates.installing() {
		w.refreshSoon()
		return
	}
	s.wakePending = false
	// 只读扫描不依赖 WebView 是否可见。立即恢复默认周期，完成后再按结果调整。
	w.scheduleRefresh(refreshNormal)
	w.runDeviceRequest(desktopRequest{Action: "scan"})
}
