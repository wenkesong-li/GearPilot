package main

import (
	"strings"
	"time"
)

const (
	refreshNormal    = 30 * time.Second
	refreshRetry     = 5 * time.Second
	refreshWakeDelay = time.Second
)

// 接收器仍在线时，鼠标唤醒未必产生 USB 插拔消息。没有有效读数也要继续轮询。
func (m *batteryMonitor) refreshDelay() time.Duration {
	if len(m.devices) == 0 || m.current().Status != "online" {
		return refreshRetry
	}
	for _, d := range m.devices {
		if d.Status != "online" || (d.Capabilities.Battery && d.Battery.Percent == nil && d.Battery.Level == "") {
			return refreshRetry
		}
	}
	return refreshNormal
}

// 应用在鼠标休眠时启动，首次快照可能只含接收器或配对槽。
// 仅把未解析的标识补全为同一接口唯一在线的子设备。已解析的身份永远按完整 ID 恢复。
func (m *batteryMonitor) selectDevice(id string) {
	if id == m.selected {
		return
	}
	m.selected = id
	m.unresolved = false
	d := m.current()
	if d.ID != "" && d.Status != "online" && !strings.Contains(id, "#id=") && !strings.Contains(id, "#model=") {
		m.unresolved = true
	}
}

func (m *batteryMonitor) resolveSelection() *selectionChange {
	if !m.unresolved {
		return nil
	}
	if d := m.current(); d.ID != "" {
		if d.Status == "online" {
			m.unresolved = false
		}
		return nil
	}
	var match string
	for _, d := range m.devices {
		suffix, ok := strings.CutPrefix(d.ID, m.selected)
		if !ok || !(strings.HasPrefix(suffix, "#id=") || strings.HasPrefix(suffix, "#slot=") || strings.HasPrefix(suffix, "#model=")) {
			continue
		}
		if match != "" || d.Status != "online" {
			return nil
		}
		match = d.ID
	}
	if match == "" {
		return nil
	}
	change := &selectionChange{From: m.selected, To: match}
	m.selectDevice(match)
	return change
}

// 后台扫描期间收到的前台设置，只能对仍唯一在线的原设备执行一次。
func (m *batteryMonitor) canResume(r desktopRequest) bool {
	switch r.Action {
	case "profiles", "saveProfile", "editProfile", "deleteProfile":
		return true
	case "keyboard", "onboard", "hostMode", "onboardMode", "setDPI", "setRate", "restoreProfile":
		matches := 0
		for _, d := range m.devices {
			if d.ID == r.DeviceID {
				if d.Status != "online" {
					return false
				}
				matches++
			}
		}
		return matches == 1
	}
	return false
}
