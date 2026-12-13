//go:build windows

package main

import (
	"encoding/binary"
	"testing"
	"time"
	"unicode/utf16"
)

func TestKeyboardPollWhileIdleAndAfterReconnect(t *testing.T) {
	cache := keyboardPollCache{entries: make(map[string]keyboardPoll)}
	at := time.Now()
	reads := 0
	probe := func() (device, error) {
		reads++
		if reads == 1 {
			return device{}, errAsleep
		}
		return powerDevice("receiver", usbID{0x3837, 0x3033}, powerKeyboard("mchose", "G75 V2", glwPower), "无线接收器", reading{Percent: 80}, ""), nil
	}
	check := func(after time.Duration, active, wantDevice bool, wantReads int) {
		t.Helper()
		d, err := cache.query("receiver", at.Add(after), active, probe)
		if (err == nil) != wantDevice || reads != wantReads {
			t.Fatalf("after %v active %v: reads %d, error %v", after, active, reads, err)
		}
		if wantDevice && (d.ID != "receiver" || len(deviceFeatures(d).Notes) < 2) {
			t.Fatal("missing cached device or read time")
		}
	}
	check(0, false, false, 0)
	check(time.Second, true, false, 1)
	check(5*time.Second, true, false, 1)
	check(6*time.Second, true, true, 2)
	check(65*time.Second, true, true, 2)
	check(3*time.Minute, false, true, 2)
	check(12*time.Minute, false, false, 2)
	check(12*time.Minute, true, true, 3)
	cache.forgetDisconnected(nil)
	check(13*time.Minute, true, true, 4)
}

func TestDesktopRazerKeyboardPower(t *testing.T) {
	count := 0
	for pid, m := range models {
		if m.Kind != "键盘" {
			continue
		}
		if supportedRazerPID(pid, false) || supportedRazerPID(pid, true) != m.Battery {
			t.Fatalf("bad USB dispatch: %04x", pid)
		}
		if !m.Battery {
			continue
		}
		count++
		if !hasMouseCommands(pid) {
			t.Fatal("power channel missing")
		}
		c := &testChannel{}
		d := guiReadDevice(device{Info: m, PID: pid, ID: "razer", Channels: []featureChannel{c}})
		if d.Kind != "keyboard" || !d.Capabilities.DPIReadOnly || !d.Capabilities.RateReadOnly || d.Battery.Percent == nil || *d.Battery.Percent != 39 || c.calls != 2 ||
			c.requests[0][2] != m.TID || c.requests[0][8] != 0x80 || c.requests[1][8] != 0x84 {
			t.Fatalf("%04x: %+v", pid, d)
		}
	}
	if count != 16 {
		t.Fatal(count)
	}
	if _, extra := extraPathID("hid#vid_1532&pid_025c&mi_02"); extra {
		t.Fatal("keyboard intercepted by mouse detection")
	}
}

func TestPowerDescriptorIsolation(t *testing.T) {
	for _, v := range []struct {
		key               usbID
		path, product     string
		page, usage, size uint16
		id                byte
	}{
		{usbID{0x05ac, 0x024f}, "mi_03", "", 0xff60, 0x61, 33, 0},
		{usbID{0x0c45, 0xfefc}, "mi_03", "", 0xff80, 1, 33, 0},
		{usbID{0x3554, 0xfa09}, "mi_01", "AULA F75", 0xff02, 2, 20, 0x13},
		{usbID{0x3837, 0x3033}, "mi_01", "MCHOSE K99 V3 2.4G", 0xff31, 0x74, 65, 0},
		{usbID{0x320f, 0x5088}, "mi_01", "VGN N75 PRO 2.4G Dongle", 0xff1c, 0x92, 32, 4},
		{usbID{0x0b05, 0x1ace}, "mi_02", "", 0xff02, 1, 64, 1},
		{usbID{0x0b05, 0x1ace}, "mi_02", "", 0xff00, 2, 64, 2},
		{usbID{0x0b05, 0x1ace}, "mi_02", "", 0xff01, 3, 64, 3},
		{usbID{0x0b05, 0x1a72}, "mi_00", "", 0xff00, 1, 65, 0},
		{usbID{0x3434, 0xd030}, "mi_01", "", 0xff60, 0x61, 33, 0},
	} {
		path := "hid#vid_0000&pid_0000&" + v.path + "#test"
		valid := hidCaps{UsagePage: v.page, Usage: v.usage, InputLength: v.size, OutputLength: v.size}
		has := func(kind uintptr, id byte) bool { return id == v.id && kind < 2 }
		if _, ok := matchPowerLayout(v.key, path, v.product, valid, has); !ok {
			t.Fatalf("unexpected rejection: %+v", v)
		}
		if _, ok := matchPowerLayout(v.key, path, v.product, valid, func(uintptr, byte) bool { return false }); ok {
			t.Fatal("missing report id")
		}
		bad := valid
		bad.InputLength--
		if _, ok := matchPowerLayout(v.key, path, v.product, bad, has); ok {
			t.Fatal("truncated descriptor")
		}
		bad = valid
		bad.UsagePage, bad.Usage = 1, 6
		if _, ok := matchPowerLayout(v.key, path, v.product, bad, has); ok {
			t.Fatal("standard keyboard input collection")
		}
	}
}

func TestBluetoothPowerAndDeduplication(t *testing.T) {
	for s, want := range map[string]string{"Input.Mouse": "鼠标", "Input.Keyboard": "键盘", "Audio.Headphones": "", "Input.Gaming": "", "Input.Keyboard\x00Input.Mouse": "键盘"} {
		var b []byte
		for _, w := range utf16.Encode([]rune(s + "\x00\x00")) {
			b = binary.LittleEndian.AppendUint16(b, w)
		}
		if got := bluetoothKind(b, nil); got != want {
			t.Fatal(s, got)
		}
	}
	k := powerKeyboard("generic", "Wireless Keyboard", 0)
	first := powerDevice("bluetooth:a", usbID{}, k, "蓝牙", reading{Percent: 82}, "")
	second := powerDevice("bluetooth:b", usbID{}, k, "蓝牙", reading{Percent: 70}, "")
	native := device{ID: "bluetooth:046d:a#id=unit", VID: 0x046d, Info: modelInfo{Name: "MX Keys", Kind: "键盘", Connection: "蓝牙"}}
	ds := mergeBluetooth([]device{native}, []device{first, second})
	if len(ds) != 2 {
		t.Fatalf("unexpected merge: %d", len(ds))
	}
	d1, d2 := guiReadDevice(ds[0]), guiReadDevice(ds[1])
	if d1.Vendor != "logitech" || d2.VID != 0 || d2.Vendor != "generic" || *d1.Battery.Percent != 82 || *d2.Battery.Percent != 70 || d2.Battery.Charging != nil {
		t.Fatal(d1, d2)
	}
}
