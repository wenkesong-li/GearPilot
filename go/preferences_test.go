package main

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func TestSettingsBoundary(t *testing.T) {
	p := defaultPreferences()
	r := desktopRequest{Token: strings.Repeat("a", 64), ID: "1", Action: "savePreferences", Preferences: &p}
	check := func(valid bool) {
		raw, _ := json.Marshal(r)
		if _, err := decodeDesktopRequest(string(raw), r.Token); (err == nil) != valid {
			t.Fatalf("unexpected validation result %v", err)
		}
	}
	check(true)
	p.Theme = "pink"
	check(false)
	p.Theme = "light"
	p.Style = "soft"
	p.Accent = "violet"
	check(true)
	p.Accent = "other"
	check(false)
	p.Accent = "jade"
	p.Threshold = 75
	check(false)
	p.Threshold = 10
	p.Close = "invalid"
	check(false)
	p.Close = "minimize"
	p.Progress = false
	check(true)
	p.Close = "tray"
	check(true)
	r.Action = "scan"
	check(false)
	r.Action = "savePreferences"
	r.Preferences = nil
	check(false)
}
func TestDPIPresetPreferences(t *testing.T) {
	for _, values := range [][]int{nil, {}, {400, 875, 1200, 44000, 65535}} {
		p := defaultPreferences()
		p.DPIPresets = values
		data, err := json.Marshal(p)
		var loaded preferences
		if err != nil || json.Unmarshal(data, &loaded) != nil || !loaded.valid() ||
			(loaded.DPIPresets == nil) != (values == nil) || !slices.Equal(loaded.DPIPresets, values) {
			t.Fatalf("DPI shortcut round trip failed: %s", data)
		}
	}
	for _, values := range [][]int{{0}, {-1}, {65536}, {900, 900}, {1000, 900}} {
		p := defaultPreferences()
		p.DPIPresets = values
		if p.valid() {
			t.Fatalf("invalid shortcuts accepted: %v", values)
		}
	}
}

func TestLegacyPreferencesAndRestoreEntry(t *testing.T) {
	p := defaultPreferences()
	if err := json.Unmarshal([]byte(`{"theme":"dark","trayNumber":false,"badge":false,"close":"tray"}`), &p); err != nil {
		t.Fatal(err)
	}
	if !p.valid() || !p.Tray || !p.Taskbar || p.KeepTaskbar || p.AutoUpdate || p.Badge || p.TrayNumber || p.Theme != "dark" {
		t.Fatal(p)
	}
	if p.keepButton(true) || !p.keepButton(false) {
		t.Fatal("托盘常规模式或故障回退异常")
	}
	p.KeepTaskbar = true
	if !p.keepButton(true) {
		t.Fatal("常驻设置被忽略")
	}
	p.Taskbar = false
	if p.keepButton(true) || !p.valid() {
		t.Fatal("仅托盘模式错误")
	}
	p.Tray = false
	if p.valid() {
		t.Fatal("允许关闭两个恢复入口")
	}
	p.Taskbar = true
	if !p.valid() || !p.keepButton(false) {
		t.Fatal("仅任务栏模式错误")
	}
}
func TestMonitorSelectionAndAlerts(t *testing.T) {
	var m batteryMonitor
	n, charging := 20, false
	d := guiDevice{ID: "a", Status: "online", Battery: guiBattery{Percent: &n, Charging: &charging}}
	other := guiDevice{ID: "b"}
	m.update([]guiDevice{d, other})
	if m.current().ID != "a" || !m.shouldWarn(d, 20) || m.shouldWarn(d, 20) {
		t.Fatal("首次提醒或去重失败")
	}
	m.update([]guiDevice{other})
	if m.current().ID != "" || m.shouldWarn(m.current(), 20) {
		t.Fatal("断开后切换了设备")
	}
	m.update([]guiDevice{other, d})
	if m.current().ID != "a" || m.shouldWarn(d, 20) {
		t.Fatal("重连后重复提醒")
	}
	charging = true
	if m.shouldWarn(d, 20) {
		t.Fatal("充电时不应提醒")
	}
	charging = false
	n = 0
	if m.shouldWarn(d, 0) || !m.shouldWarn(d, 10) {
		t.Fatal("提醒开关无效")
	}
}
