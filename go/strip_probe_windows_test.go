//go:build gui && windows

package main

import (
	"os"
	"runtime"
	"testing"
	"time"
	"unsafe"
)

func TestStripNativeProbe(t *testing.T) {
	if os.Getenv("RAZER_GUI_TEST") != "1" {
		t.Skip("requires interactive desktop")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	ctx, err := beginDesktopDPI()
	if err != nil {
		t.Fatal(err)
	}
	defer ctx.Close()
	ole := systemDLL("ole32.dll")
	hr, _, _ := ole.NewProc("CoInitializeEx").Call(0, 0)
	if int32(hr) < 0 {
		t.Fatal(hr)
	}
	defer ole.NewProc("CoUninitialize").Call()
	var version [71]uint32
	version[0] = uint32(unsafe.Sizeof(version))
	systemDLL("ntdll.dll").NewProc("RtlGetVersion").Call(uintptr(unsafe.Pointer(&version)))
	client := automationClient()
	if client == nil {
		t.Fatal("UI Automation unavailable")
	}
	defer desktopCOM(client, 2)
	space := measureStrip(client, version[3] >= 22000)
	t.Logf("Windows %d, DPI %d, %d occupied regions, layout %+v", version[3], space.dpi, len(space.occupied), space.place("auto", 3))
	if space.dpi == 0 {
		t.Error("cannot locate taskbar buttons")
	}
}

func checkNativeIndicators(t *testing.T, w *desktopWindow) {
	t.Helper()
	s := &w.shell
	oldMonitor, oldPrefs := s.monitor, s.prefs
	defer func() { s.monitor, s.prefs = oldMonitor, oldPrefs; w.renderBattery() }()
	a, b := 68, 32
	s.monitor = batteryMonitor{selected: "a", devices: []guiDevice{
		{ID: "a", Name: "罗技 PRO X SUPERLIGHT (GPW2)", Status: "online", Battery: guiBattery{Percent: &a}},
		{ID: "b", Name: "VGN 蜻蜓 F1 Pro", Status: "online", Battery: guiBattery{Percent: &b}},
	}}
	s.prefs.TrayEach = true
	s.prefs.Threshold = 0
	w.renderBattery()
	if s.extraTray != 1 || s.strip.window == 0 || len(s.strip.rows) != 2 {
		t.Fatal("多鼠标托盘或底部电量条初始化失败")
	}
	w.hide()
	defer restoreWindow(w.hwnd)
	start := time.Now()
	if err := desktopIntegrationPump(6*time.Second, func() (bool, error) {
		return s.strip.space.dpi > 0 && (s.strip.layout.columns > 0 || time.Since(start) > 3*time.Second), nil
	}); err != nil {
		t.Fatal("任务栏探测失败", err)
	}
	if s.strip.layout.columns > 0 {
		win := s.strip.window
		if v, _, _ := desktopUser32.NewProc("IsWindowVisible").Call(win); v == 0 {
			t.Fatal("底部电量条未显示")
		}
		desktopUser32.NewProc("UpdateWindow").Call(win)
		desktopUser32.NewProc("SendMessageW").Call(win, 0x200, 0, 0)
		if v, _, _ := desktopUser32.NewProc("IsWindowVisible").Call(s.strip.detail); v == 0 {
			t.Fatal("多设备悬停详情未显示")
		}
		desktopUser32.NewProc("UpdateWindow").Call(s.strip.detail)
		desktopUser32.NewProc("SendMessageW").Call(win, 0x2a3, 0, 0)
		if v, _, _ := desktopUser32.NewProc("IsWindowVisible").Call(s.strip.detail); v != 0 {
			t.Fatal("悬停详情未收起")
		}
		t.Log("已验证任务栏多设备显示和悬停窗口")
	} else {
		t.Log("任务栏已满，跳过悬停窗口验证")
	}
	s.prefs.StripAll = false
	w.renderBattery()
	if len(s.strip.rows) != 1 || s.strip.rows[0].id != "a" || s.extraTray != 1 {
		t.Fatal("底部电量条设置影响了托盘")
	}
	s.monitor.update(s.monitor.devices[:1])
	w.renderBattery()
	if s.extraTray != 0 {
		t.Fatal("鼠标断开后未清理托盘")
	}
	s.prefs.Strip = "off"
	w.renderBattery()
	if s.strip.window != 0 || s.strip.detail != 0 || !s.added {
		t.Fatal("关闭底部电量条时未正确清理窗口或影响了托盘")
	}
}
