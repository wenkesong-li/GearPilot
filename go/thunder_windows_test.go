package main

import (
	"bytes"
	"testing"
)

func TestThunderIsolationAndIdentity(t *testing.T) {
	for k, m := range thunderMice {
		v, ok := thunderIdentity(k, "USB Mouse", "", 2)
		if !ok || v.Vendor != "thunderobot" || v.Info.Name != "ThundeRobot "+m.model || (v.Info.Connection == "无线接收器") != m.wireless || v.Backend != nil || guiReadDevice(v).Status != "identified" {
			t.Fatal(k, v)
		}
		if _, ok = thunderIdentity(k, "USB Mouse", "", 6); ok {
			t.Fatal("extra keyboard", k)
		}
	}
	vic := usbID{0x372e, 0x105b}
	for _, name := range []string{"VIC68 SE 8K", "THUNDEROBOT VIC68SEpro 8K", "雷神 机械键盘"} {
		d, ok := thunderIdentity(vic, name, "", 6)
		if !ok || d.Info.Kind != "键盘" || d.configure != nil || guiReadDevice(d).Capabilities.Battery {
			t.Fatal(name, d)
		}
	}
	for _, n := range []string{"USB Keyboard", "IPI G65", "ThundeRobot Headset", "ThundeRobot Bootloader"} {
		if _, ok := thunderIdentity(vic, n, "", 6); ok {
			t.Fatal(n)
		}
	}
	for _, pid := range []uint16{0xf5d5, 0xf54f, 0xf55e, 0xf54d, 0xf511} {
		key := usbID{0x3554, pid}
		if _, ok := thunderML6(key, "Wireless Mouse", "CompX"); ok {
			t.Fatal("shared PID", pid)
		}
		p, ok := thunderML6(key, "ML6 PRO", "")
		if !ok || p.protocol != compX || p.vendor != "thunderobot" {
			t.Fatal(pid)
		}
	}
	if bluetoothVendor("雷神键盘") != "thunderobot" || bluetoothVendor("Razer Viper") != "razer" {
		t.Fatal("Bluetooth brand")
	}
}

func TestThunderPowerFrames(t *testing.T) {
	for key, model := range powerModels {
		if model.protocol != nearlinkInfo && model.protocol != thunderMiniPower {
			continue
		}
		has := func(t uintptr, id byte) bool { return t == 2 && id == 3 || t < 2 && id == 11 }
		c := hidCaps{UsagePage: 0xffa0, Usage: 2, InputLength: 64, OutputLength: 64}
		request := []byte{11, 0x13, 0, 0}
		offset := 18
		if model.protocol == thunderMiniPower {
			c = hidCaps{FeatureLength: 64}
			if _, ok := matchPowerLayout(key, "", "Unknown", c, has); ok {
				t.Fatal("unconfirmed mini")
			}
			request = []byte{3, 0x87, 0, 0, 1, 0, 2, 0}
			offset = 8
		}
		ch, ok := matchPowerLayout(key, "", model.name, c, has)
		if !ok || ch.size != 64 || ch.report != request[0] {
			t.Fatal(key, ch)
		}
		if _, ok = matchPowerLayout(key, "", model.name, c, func(uintptr, byte) bool { return false }); ok {
			t.Fatal("wrong report")
		}
		read := func(q []byte, match func([]byte) bool) ([]byte, error) {
			if !bytes.Equal(q, request) {
				t.Fatal(q)
			}
			b := make([]byte, 64)
			copy(b, q)
			if match(b) {
				t.Fatal("echo")
			}
			b[offset] = 101
			if match(b) {
				t.Fatal("invalid percent")
			}
			b[offset] = 72
			if !match(b) || match(b[:20]) {
				t.Fatal("wrong length", key)
			}
			b[1]++
			if match(b) {
				t.Fatal("unrelated report")
			}
			b[1]--
			return b, nil
		}
		d, e := readPowerChannel("usb", key, model, ch.report, 0, read)
		v := guiReadDevice(d)
		if e != nil || v.Status != "online" || v.Battery.Percent == nil || *v.Battery.Percent != 72 || !v.Capabilities.DPIReadOnly || !v.Capabilities.RateReadOnly || v.Vendor != model.vendor {
			t.Fatal(e, v)
		}
	}
}

func TestOfflinePowerDoesNotEnableKeyboardEditing(t *testing.T) {
	for _, k := range []usbID{{0x3837, 0x3033}, {0x320f, 0x5088}} {
		d := unavailablePower("usb", k, powerModels[k])
		v := guiReadDevice(d)
		if v.Status != "unavailable" || v.Kind != "keyboard" || v.Board != "" || v.Battery.Percent != nil || v.Battery.Error == "" || d.configure != nil {
			t.Fatal(v)
		}
	}
}
