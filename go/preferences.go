package main

import "errors"

type preferences struct {
	// nil uses the built-in shortcuts. An empty list hides all shortcuts.
	DPIPresets  []int  `json:"dpiPresets"`
	Theme       string `json:"theme"`
	Accent      string `json:"accent"`
	Style       string `json:"style"`
	Startup     bool   `json:"startup"`
	Tray        bool   `json:"tray"`
	Taskbar     bool   `json:"taskbar"`
	KeepTaskbar bool   `json:"keepTaskbar"`
	AutoUpdate  bool   `json:"autoUpdate"`
	Strip       string `json:"strip"`
	StripAll    bool   `json:"stripAll"`
	TrayEach    bool   `json:"trayEach"`
	TrayNumber  bool   `json:"trayNumber"`
	Progress    bool   `json:"progress"`
	Badge       bool   `json:"badge"`
	Refresh     bool   `json:"refresh"`
	Threshold   int    `json:"threshold"`
	Close       string `json:"close"`
}

func defaultPreferences() preferences {
	return preferences{Theme: "system", Accent: "ocean", Style: "minimal", Tray: true, Taskbar: true, Strip: "auto", StripAll: true, TrayNumber: true, Badge: true, Progress: true, Refresh: true, Threshold: 20, Close: "ask"}
}
func (p preferences) valid() bool {
	// Leave room for the other settings in the 16 KiB desktop request.
	if len(p.DPIPresets) > 2048 {
		return false
	}
	previous := 0
	for _, dpi := range p.DPIPresets {
		if dpi <= previous || dpi > 65535 {
			return false
		}
		previous = dpi
	}
	return (p.Tray || p.Taskbar) && (p.Theme == "dark" || p.Theme == "light" || p.Theme == "system") &&
		(p.Accent == "ocean" || p.Accent == "orange" || p.Accent == "violet" || p.Accent == "jade") &&
		(p.Strip == "off" || p.Strip == "auto" || p.Strip == "left" || p.Strip == "right") &&
		(p.Style == "minimal" || p.Style == "soft") &&
		(p.Close == "minimize" || p.Close == "ask" || p.Close == "tray" || p.Close == "exit") &&
		(p.Threshold == 0 || p.Threshold == 10 || p.Threshold == 20 || p.Threshold == 30)
}
func (r desktopRequest) validatePreferences() error {
	if (r.Action == "savePreferences") != (r.Preferences != nil) || (r.Preferences != nil && !r.Preferences.valid()) {
		return errors.New("应用设置无效")
	}
	return nil
}

// 至少保留一个可恢复窗口的入口。托盘失效时也保留任务栏按钮。
func (p preferences) keepButton(trayReady bool) bool {
	return !trayReady || !p.Tray || (p.Taskbar && p.KeepTaskbar)
}

type batteryMonitor struct {
	selected   string
	unresolved bool
	devices    []guiDevice
	alerted    map[string]bool
}

func (m *batteryMonitor) current() guiDevice {
	for _, d := range m.devices {
		if d.ID == m.selected {
			return d
		}
	}
	return guiDevice{}
}
func (m *batteryMonitor) update(devices []guiDevice) *selectionChange {
	m.devices = devices
	if m.selected == "" && len(devices) > 0 {
		m.selectDevice(devices[0].ID)
	}
	return m.resolveSelection()
}
func (m *batteryMonitor) shouldWarn(d guiDevice, limit int) bool {
	b := d.Battery
	if b.Percent == nil || d.ID == "" || d.Status != "online" {
		return false
	}
	if m.alerted == nil {
		m.alerted = make(map[string]bool)
	}
	if *b.Percent > limit || (b.Charging != nil && *b.Charging) || limit == 0 {
		delete(m.alerted, d.ID)
		return false
	}
	if m.alerted[d.ID] {
		return false
	}
	m.alerted[d.ID] = true
	return true
}
