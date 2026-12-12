package main

import (
	"testing"
	"time"
)

func TestBackgroundReadSchedule(t *testing.T) {
	var m batteryMonitor
	awake := guiDevice{ID: "a", Status: "online", Capabilities: guiCapabilities{Battery: true}, Battery: guiBattery{Percent: guiInt(0)}}
	asleep := guiDevice{ID: "b", Status: "unavailable"}
	check := func(want time.Duration, devices ...guiDevice) {
		t.Helper()
		m.update(devices)
		if got := m.refreshDelay(); got != want {
			t.Fatalf("刷新周期错误 %v，期望 %v", got, want)
		}
	}
	check(5 * time.Second)
	check(30*time.Second, awake)
	check(5*time.Second, awake, asleep)
	check(5 * time.Second)
	check(5*time.Second, asleep)
	check(30*time.Second, awake)
	awake.Battery.Percent = nil
	check(5*time.Second, awake)
	awake.Battery.Level = "充足"
	check(30*time.Second, awake)
}

func TestResolveSleepingReceiver(t *testing.T) {
	for _, suffix := range []string{"#slot=1#id=one", "#id=one", "#model=1234:5678"} {
		var m batteryMonitor
		m.update([]guiDevice{{ID: "receiver", Status: "identified"}})
		m.update(nil)
		awake := guiDevice{ID: "receiver" + suffix, Status: "online"}
		change := m.update([]guiDevice{{ID: "other", Status: "online"}, awake})
		if change == nil || change.From != "receiver" || change.To != awake.ID || m.current().ID != awake.ID {
			t.Fatal("无法恢复休眠接收器", suffix)
		}
		m.update([]guiDevice{{ID: "receiver", Status: "identified"}})
		m.update([]guiDevice{{ID: "receiver#slot=1#id=other", Status: "online"}})
		if m.current().ID != "" || m.selected != awake.ID {
			t.Fatal("切换到其他配对设备")
		}
		m.update([]guiDevice{awake})
		if m.current().ID != awake.ID {
			t.Fatal("未恢复原鼠标")
		}
	}
}
func TestNeverGuessMouseIdentity(t *testing.T) {
	for _, ids := range [][]string{{"a#slot=1", "a#slot=2"}, {"another#id=1"}, {"a#slot=1", "a#slot=1"}, {"a-other"}} {
		var m batteryMonitor
		m.update([]guiDevice{{ID: "a", Status: "identified"}})
		var devices []guiDevice
		for _, id := range ids {
			devices = append(devices, guiDevice{ID: id, Status: "online"})
		}
		if m.update(devices) != nil || m.selected != "a" {
			t.Fatal("误选其他设备", ids)
		}
	}
}

func TestForegroundWaitsForSameOnlineDevice(t *testing.T) {
	request := desktopRequest{Action: "setDPI", DeviceID: "a"}
	original := guiDevice{ID: "a", Status: "online"}
	var m batteryMonitor
	for _, list := range [][]guiDevice{nil, {{ID: "b", Status: "online"}}, {{ID: "a", Status: "unavailable"}}, {original, original}} {
		m.update(list)
		if m.canResume(request) {
			t.Fatal("不应执行已失效的请求")
		}
	}
	m.update([]guiDevice{original})
	if !m.canResume(request) {
		t.Fatal("原设备仍在线")
	}
}
