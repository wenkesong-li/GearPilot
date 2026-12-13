package main

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"
)

func TestLogitechKeyboardAndMouseShareReceiver(t *testing.T) {
	mouse, kb := newLogiSimulator(false), newLogiSimulator(false)
	kb.kind = 0
	tr := &logiReceiverSimulator{slots: map[byte]*logiSimulator{1: mouse, 3: kb}, visited: map[byte]bool{}}
	group := &logitechHIDGroup{id: "usb:bolt", pid: 0xc548, includeKeyboards: true, connection: "bolt 接收器"}
	rx, _ := logitechReceiver(group.pid)
	ds := probeLogitechGroup(group, rx, true, tr)
	defer closeDevices(ds)
	if len(ds) != 2 || ds[1].Info.Kind != "键盘" || !strings.Contains(ds[1].ID, "#slot=3") {
		t.Fatalf("missing keyboard: %+v", ds)
	}
	k := guiReadDevice(ds[1])
	if k.Kind != "keyboard" || k.Status != "online" || k.Vendor != "logitech" || k.Battery.Percent == nil || k.DPI.X != nil || len(k.Capabilities.PollRates) > 0 {
		t.Fatal(k)
	}
	if _, err := guiSelectDevice(ds, k.ID); err == nil {
		t.Fatal("keyboard accepted as a mouse")
	}
	if d := guiReadDevice(ds[0]); d.DPI.X == nil || *d.DPI.X != 800 {
		t.Fatal("mouse unavailable after keyboard read")
	}
	if kb.writes+mouse.writes != 0 {
		t.Fatal("unexpected writes")
	}
	for _, req := range kb.requests {
		if len(req) >= 6 && req[2] == 0 && req[3]&0xf0 == 0 && binary.BigEndian.Uint16(req[4:6]) >= 0x2000 {
			t.Fatalf("keyboard received sensor query %x", req)
		}
	}
}

func TestLogitechKeyboardDirectAndPairingHint(t *testing.T) {
	sim := newLogiSimulator(false)
	delete(sim.features, 5)
	group := &logitechHIDGroup{id: "bluetooth:046d:board", name: "MX Keys", keyboard: true, includeKeyboards: true, connection: "蓝牙"}
	ds := probeLogitechGroup(group, receiverInfo{}, false, sim)
	defer closeDevices(ds)
	if len(ds) != 1 || ds[0].Info.Kind != "键盘" || guiReadDevice(ds[0]).Kind != "keyboard" || !deviceFeatures(ds[0]).Battery {
		t.Fatal(ds)
	}
	if sim.writes != 0 || len(deviceFeatures(ds[0]).DPIRanges) != 0 {
		t.Fatal("keyboard type ignored")
	}
}

func samplePowerFrame(n int, prefix ...byte) []byte {
	b := make([]byte, n)
	copy(b, prefix)
	return b
}

func TestPowerProtocolReports(t *testing.T) {
	nuphy := samplePowerFrame(65, 0, 0xaa, 5, 0, 0, 1, 0x20, 0, 0, 0x80|50)
	nuphy[4] = sumPower(nuphy[5:])
	glw := samplePowerFrame(65, 0, 0xaa, 5, 0, 0, 56)
	glw[41] = 0x80 | 67
	glw[4] = sumPower(glw[5:])
	aula := samplePowerFrame(33, 0, 0x55, 0x10)
	aula[26] = 83
	by := samplePowerFrame(20, 0x13, 0x4a, 1, 0, 2, 85, 1)
	by[19] = sumPower(by[:19])
	for _, v := range []struct {
		protocol        powerProtocol
		pid             uint16
		frame           []byte
		level           int
		charging, known bool
	}{
		{sonixPower, 0xfdfd, samplePowerFrame(33, 0, 0x20, 1, 0, 57), 57, false, false},
		{nuphyIOPower, 0xa011, nuphy, 50, true, true},
		{aulaHubPower, 0xfefc, aula, 83, false, false},
		{compxKeyboard, 0xfa09, by, 85, false, true},
		{compxKeyboard, 0x2001, samplePowerFrame(20, 0x13, 0xca, 1, 0, 2, 72, 16), 72, true, true},
		{glwPower, 0x3033, glw, 67, true, true},
		{atkKeyboard, 0x5088, samplePowerFrame(32, 4, 1, 0, 0x1a, 0, 0, 0, 0, 62, 0), 62, false, true},
		{akkoPower, 0x000c, samplePowerFrame(64, 4, 0, 0, 0x1a, 0, 0, 0, 0, 84, 1), 84, true, true},
		{rogKeyboard, 0x1b06, samplePowerFrame(64, 2, 0x12, 1, 0, 0, 0, 8, 0, 0, 1, 0, 81), 81, true, true},
		{rogKeyboard, 0x1a07, samplePowerFrame(65, 0, 0x12, 1, 0, 0, 0, 71, 4, 1, 0, 10, 71), 71, false, true},
		{rogMouse, 0x1c0e, samplePowerFrame(64, 3, 0x12, 7, 0, 0, 55), 55, false, true},
		{rogMouse, 0x1949, samplePowerFrame(65, 0, 0x12, 7, 0, 0, 3), 75, false, true},
		{keychronRaw, 0x1260, samplePowerFrame(33, 0, 0xa7, 0x31, 68, 1), 68, true, true},
		{keychronRaw, 0x0a50, samplePowerFrame(33, 0, 0xa4, 25, 0, 0, 0), 25, false, true},
		{keychronMouse, 0xd030, samplePowerFrame(16, 0x51, 6, 1, 0, 0x34, 0x34, 0x33, 0xd0, 0, 0, 0, 49, 0), 49, false, true},
		{apexPower, 0x1624, []byte{0, 0x12, 0x8b}, 50, true, true},
		{ikbcPower, 0x1202, []byte{6, 0, 0, 0, 0, 0, 0, 78}, 78, false, false},
		{dareuPower, 0x0042, samplePowerFrame(65, 10, 0x12, 0, 7, 0x80, 0, 0, 1, 7, 10), 70, true, true},
	} {
		q := powerRequest(v.protocol, v.pid, v.frame[0])
		if v.protocol == atkKeyboard {
			copy(v.frame, q)
		}
		r, err := parsePower(v.protocol, v.pid, q, v.frame)
		if err != nil || r.Percent != v.level || r.ChargeKnown != v.known || r.Charging != v.charging {
			t.Fatalf("%04x: %+v %v", v.pid, r, err)
		}
		bad := bytes.Clone(v.frame)
		bad[0] ^= 1
		for _, b := range [][]byte{nil, v.frame[:2], bad, make([]byte, len(v.frame)), samplePowerFrame(len(v.frame), q...)} {
			if _, e := parsePower(v.protocol, v.pid, q, b); e == nil {
				t.Fatalf("invalid report accepted: %04x %x", v.pid, b)
			}
		}
	}
	by[19]++
	nuphy[4]++
	if _, err := parsePower(nuphyIOPower, 0xa011, powerRequest(nuphyIOPower, 0xa011, 0), nuphy); err == nil {
		t.Fatal("接受了损坏的 NuPhy 电量报告")
	}
	glw[41]--
	if _, e := parsePower(compxKeyboard, 0xfa09, by[:2], by); e == nil {
		t.Fatal("CompX checksum")
	}
	if _, e := parsePower(glwPower, 0x3033, glw[:1], glw); e == nil {
		t.Fatal("GLW checksum")
	}
}

func TestPowerPairingAndRouting(t *testing.T) {
	b := samplePowerFrame(64, 1, 0xa0, 0, 2, 0, 0x25, 0x1c, 2, 4, 0x0e, 0x1c, 3, 5)
	pairs, e := omniDevices(b)
	if e != nil || pairs[rogKeyboard] != 0x1c25 || pairs[rogMouse] != 0x1c0e {
		t.Fatal(pairs, e)
	}
	b[9], b[10] = 0x85, 0x1a
	if _, e = omniDevices(b); e == nil {
		t.Fatal("two keyboards on one channel")
	}
	b[3] = 15
	if _, e = omniDevices(b); e == nil {
		t.Fatal("bad pair count")
	}
	var rows []guiDevice
	for _, p := range []powerProtocol{rogKeyboard, rogMouse} {
		report := byte(2)
		m := powerKeyboard("asus", omniKeyboards[pairs[p]], p)
		if p == rogMouse {
			report = 3
			m = powerMouse("asus", omniMice[pairs[p]], p)
		}
		d, e := readPowerChannel("omni", usbID{0xb05, 0x1ace}, m, report, pairs[p], func(q []byte, match func([]byte) bool) ([]byte, error) {
			kb, mouse := samplePowerFrame(64, 2, 0x12, 1, 0, 0, 0, 47), samplePowerFrame(64, 3, 0x12, 7, 0, 0, 82)
			if match(kb) == match(mouse) {
				t.Fatal("cross-channel reply")
			}
			if match(kb) {
				return kb, nil
			}
			return mouse, nil
		})
		if e != nil {
			t.Fatal(e)
		}
		rows = append(rows, guiReadDevice(d))
		if _, _, e := d.Backend.SetRate(1000); e == nil {
			t.Fatal("unexpected write")
		}
	}
	var monitor batteryMonitor
	monitor.update(rows)
	if rows[0].ID == rows[1].ID || rows[0].Kind != "keyboard" || rows[1].Kind != "mouse" || *rows[0].Battery.Percent != 47 || *rows[1].Battery.Percent != 82 || len(monitor.indicators()) != 2 {
		t.Fatal(rows)
	}
	slots := samplePowerFrame(33, 0, 0xb2, 2, 0x34, 0x34, 0x50, 10, 0, 0x34, 0x34, 0x60, 0x12, 1)
	if p, e := keychronSlot(slots); e != nil || p != 0x1260 {
		t.Fatal(p, e)
	}
	slots[2] = 22
	if _, e := keychronSlot(slots); e == nil {
		t.Fatal("bad count")
	}
	if slot, e := dareuSlot(samplePowerFrame(65, 10, 2, 6, 0, 0xa0, 0, 0, 2, 0, 0, 0, 1)); e != nil || slot != 2 {
		t.Fatal(slot, e)
	}
}

func TestPowerProductGates(t *testing.T) {
	for _, s := range []struct {
		key     usbID
		product string
		vendor  string
	}{
		{usbID{0x320f, 0x5088}, "VGN N75 PRO 2.4G Dongle", "vgn"},
		{usbID{0x320f, 0x5088}, "ATK V75X 2.4G Dongle", "atk"},
		{usbID{0x320f, 0x5088}, "Other 2.4G Dongle", ""},
		{usbID{0x3837, 0x3033}, "MCHOSE K87S 2.4G", ""},
		{usbID{0x3837, 0x3033}, "MCHOSE G75 V2 2.4G", "mchose"},
		{usbID{0x3554, 0xfa09}, "AULA F75", "aula"},
		{usbID{0x05ac, 0x024f}, "AJAZZ AK820 MAX", "ajazz"},
	} {
		m, ok := powerModelForProduct(s.key, s.product)
		if ok != (s.vendor != "") || (ok && m.vendor != s.vendor) {
			t.Fatal(s, m)
		}
	}
	for key := range powerModels {
		if _, ok := extraMice[key]; ok || mchoseUSBSupported(key.vid, key.pid) {
			t.Fatalf("conflicting USB id %v", key)
		}
	}
}
