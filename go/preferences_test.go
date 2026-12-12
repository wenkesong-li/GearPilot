package main

import (
	"encoding/json"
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
