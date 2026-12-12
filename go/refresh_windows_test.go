//go:build gui && windows

package main

import (
	"testing"
	"time"
)

// 真实窗口隐藏到托盘，以模拟设备走完 Windows 定时器、后台枚举、通知区和 Vue 的回传。
func checkHiddenRefresh(t *testing.T, w *desktopWindow, rendered *bool) {
	t.Helper()
	s := &w.shell
	real, monitor, prefs := w.service, s.monitor, s.prefs
	id := monitor.selected
	if id == "" {
		id = "sleep-test"
	}
	asleep, awake, steady := guiUsableBackend(), guiUsableBackend(), guiUsableBackend()
	steady.battery.Percent = 71
	asleep.batteryErr, asleep.dpiErr, asleep.rateErr = errAsleep, errAsleep, errAsleep
	awake.battery.Percent = 73
	calls := 0
	w.service = newGUIService(func() ([]device, error) {
		calls++
		backend := awake
		if calls == 1 {
			backend = asleep
		} else if calls >= 3 {
			backend = steady
		}
		return []device{guiFixtureDevice(id, backend)}, nil
	})
	defer func() {
		w.service.Close()
		w.service = real
		s.monitor, s.prefs = monitor, prefs
		w.scheduleRefresh(refreshNormal)
		w.renderBattery()
		restoreWindow(w.hwnd)
	}()
	s.prefs.Refresh = false
	s.prefs.Strip = "off"
	w.hide()
	w.shellEvent(0x218, 0x12, 0)
	w.shellEvent(0x113, refreshTimer, 0)
	if s.wakePending || w.busy.Load() {
		t.Fatal("已关闭自动读取，仍启动扫描")
	}
	s.prefs.Refresh = true
	w.shellEvent(0x218, 0x12, 0)
	w.shellEvent(0x219, 7, 0)
	if !s.wakePending {
		t.Fatal("未响应系统唤醒或 USB 变化")
	}
	if err := desktopIntegrationPump(4*time.Second, func() (bool, error) {
		return !w.busy.Load() && !s.wakePending && s.monitor.current().Status == "unavailable", nil
	}); err != nil {
		t.Fatal("未取得模拟休眠状态", err)
	}
	start := time.Now()
	if err := desktopIntegrationPump(9*time.Second, func() (bool, error) {
		current := s.monitor.current()
		return !w.busy.Load() && current.Status == "online" && current.Battery.Percent != nil && *current.Battery.Percent == 73, nil
	}); err != nil {
		t.Fatal("没有插拔消息时未自动恢复", err)
	}
	elapsed := time.Since(start)
	if calls != 2 || s.number == 0 || !s.added || awake.closes != 1 || asleep.closes != 1 || awake.dpiCalls+awake.rateCalls+asleep.dpiCalls+asleep.rateCalls != 0 {
		t.Fatalf("重复扫描、句柄未释放、托盘未恢复或存在意外写入，扫描次数 %d", calls)
	}
	restoreWindow(w.hwnd)
	if err := desktopIntegrationPump(4*time.Second, func() (bool, error) { return *rendered, nil }); err != nil {
		t.Fatal("Vue 未显示恢复后的电量", err)
	}
	t.Logf("后台唤醒刷新通过，重试耗时 %s，托盘和界面电量一致", elapsed.Round(time.Millisecond))
	w.hide()
	start = time.Now()
	if err := desktopIntegrationPump(35*time.Second, func() (bool, error) {
		d := s.monitor.current()
		return !w.busy.Load() && d.Battery.Percent != nil && *d.Battery.Percent == 71, nil
	}); err != nil {
		t.Fatal("恢复在线后未继续定时刷新", err)
	}
	if calls != 3 || steady.closes != 1 || steady.dpiCalls+steady.rateCalls != 0 {
		t.Fatal("正常轮询未保持单次只读")
	}
	t.Logf("后台唤醒后正常刷新耗时 %s", time.Since(start).Round(time.Millisecond))
}
