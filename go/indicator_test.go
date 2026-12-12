package main

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf16"
)

func TestIndicatorSettingsMigration(t *testing.T) {
	p := defaultPreferences()
	if err := json.Unmarshal([]byte(`{"taskbar":false,"tray":true,"theme":"dark","trayNumber":false}`), &p); err != nil {
		t.Fatal(err)
	}
	if !p.valid() || p.Taskbar || p.Strip != "auto" || !p.StripAll || p.TrayEach || p.TrayNumber || p.Theme != "dark" {
		t.Fatal(p)
	}
	for _, v := range []string{"left", "right", "off", "auto", "bad"} {
		p.Strip = v
		if p.valid() != (v != "bad") {
			t.Fatal(v)
		}
	}
}

func TestMultiIndicatorOrderAndStatus(t *testing.T) {
	n, full, charging := 0, 100, true
	m := batteryMonitor{selected: "b", devices: []guiDevice{
		{ID: "a", Name: "罗技 PRO X SUPERLIGHT (GPW2)", Status: "online", Battery: guiBattery{Percent: &n}},
		{ID: "b", Name: "罗技 PRO X SUPERLIGHT (GPW2)", Status: "online", Battery: guiBattery{Percent: &full, Charging: &charging}},
		{ID: "c", Name: "VGN 蜻蜓 F1 Pro", Status: "unavailable", Battery: guiBattery{Percent: &full}},
		{ID: "d", Name: "Receiver", Status: "identified"},
	}}
	rows := m.indicators()
	if len(rows) != 3 || rows[0].short != "#2 GPW2" || rows[1].short != "#1 GPW2" || rows[2].short != "F1 Pro" {
		t.Fatal(rows)
	}
	if title := indicatorTitle(rows); !strings.Contains(title, "#2 GPW2 100%") || !strings.Contains(title, "F1 Pro —") {
		t.Fatal(title)
	}
	tip := indicatorTip(rows)
	if !strings.Contains(tip, "#2 GPW2 · 100% · 充电中") || !strings.Contains(tip, "#1 GPW2 · 0%") || !strings.Contains(tip, "暂不可用") || rows[2].compact() != "—" {
		t.Fatal(tip)
	}
	m.selected = "a"
	if m.indicators()[0].short != "#1 GPW2" {
		t.Fatal("同名编号随选择改变")
	}
	if m.shouldWarn(m.devices[1], 20) || !m.shouldWarn(m.devices[0], 20) || m.shouldWarn(m.devices[0], 20) {
		t.Fatal("提醒应独立去重")
	}
	m.update(nil)
	if len(m.indicators()) != 0 || strings.Contains(indicatorTip(nil), "%") {
		t.Fatal("断开后仍显示读数")
	}
}

func TestIndicatorTipBound(t *testing.T) {
	var rows []indicatorRow
	for i := 0; i < 12; i++ {
		name := strings.Repeat("🖱", 100)
		rows = append(rows, indicatorRow{name: name, short: name, value: "100%", charging: true})
		tip := indicatorTip(rows)
		if len(utf16.Encode([]rune(tip))) > 127 || strings.Contains(tip, "�") || !strings.Contains(tip, "100%") {
			t.Fatal(tip)
		}
	}
	if !strings.Contains(indicatorTip(rows), "另有 6 台") {
		t.Fatal(indicatorTip(rows))
	}
}

func TestStripSpace(t *testing.T) {
	// 居中任务栏，右边还有另一个常驻工具。
	s := stripSpace{bar: stripRect{0, 900, 1300, 944}, dpi: 96, occupied: []stripRect{{1120, 900, 1300, 944}, {400, 900, 760, 944}, {0, 900, 44, 944}}}
	for _, side := range []string{"auto", "left", "right"} {
		layout := s.place(side, 4)
		if layout.columns != 2 || layout.rows != 2 || (layout.box.left < 400) != (side == "left") {
			t.Fatal(side, layout)
		}
		for _, r := range s.occupied {
			if layout.box.overlaps(r) {
				t.Fatal(side, r)
			}
		}
	}
	if s.place("auto", 0).columns != 0 || s.place("off", 3).columns != 0 {
		t.Fatal("未隐藏")
	}
	s = stripSpace{bar: stripRect{72, 2100, 3270, 2160}, dpi: 144, occupied: []stripRect{{76, 2100, 3011, 2160}}}
	layout := s.place("auto", 5)
	if layout.rows != 2 || layout.columns != 1 || layout.box.right != 3262 {
		t.Fatal(layout)
	}
	s.bar.bottom = 2140
	if s.place("auto", 2).rows != 1 {
		t.Fatal("窄任务栏应使用单行")
	}
	s.bar.right = 3090
	if s.place("auto", 1).columns > 0 {
		t.Fatal("空间不足仍显示")
	}
	s.occupied = nil
	if s.place("auto", 1).columns > 0 {
		t.Fatal("无法识别空位时仍显示")
	}
}
