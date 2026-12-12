package main

import (
	"bytes"
	"testing"
)

func TestSteelSeriesCatalogAndReports(t *testing.T) {
	if len(steelModels) != 22 {
		t.Fatal("unexpected catalog size")
	}
	for pid, m := range steelModels {
		q := steelQuery(pid)
		want := []byte{0x92}
		if m.connection == "无线接收器" {
			want[0] = 0xd2
		}
		if pid == 0x1726 || pid == 0x172b || pid == 0x1830 || pid == 0x1872 {
			want = []byte{0xaa, 1}
		}
		if !bytes.Equal(q, want) {
			t.Errorf("pid %x query %x", pid, q)
		}
	}
	for _, c := range []struct {
		pid      uint16
		b        []byte
		percent  int
		charging bool
	}{
		{0x1838, []byte{0, 0x8b}, 50, true}, {0x184a, []byte{0, 1}, 0, false}, {0x1854, []byte{0, 21}, 100, false},
		{0x1726, []byte{47, 0, 1}, 47, true}, {0x1872, []byte{100, 0, 0}, 100, false},
	} {
		r, e := steelBattery(c.pid, c.b)
		if e != nil || r.Percent != c.percent || !r.ChargeKnown || r.Charging != c.charging {
			t.Errorf("pid %x %+v %v", c.pid, r, e)
		}
	}
	for _, pid := range []uint16{0x1838, 0x1726, 0xffff} {
		for _, b := range [][]byte{nil, {0}, {0, 0}, {101, 22, 1}} {
			if _, e := steelBattery(pid, b); e == nil {
				t.Fatalf("unexpected frame %x %x", pid, b)
			}
		}
	}
	if steelQuery(0xffff) != nil {
		t.Fatal("unknown query")
	}
}

func TestSteelSeriesReadOnly(t *testing.T) {
	calls := 0
	d := device{VID: steelVID, PID: 0x1838, Info: modelInfo{Name: "Aerox 3 Wireless"}, Backend: steelBackend{read: func() (reading, error) { calls++; return reading{Percent: 65}, nil }}}
	if r := readMouse(d); r.Err != nil || r.Reading.Percent != 65 || calls != 1 {
		t.Fatal(r.Err)
	}
	if _, sent, e := setMouseDPI(d, dpiValue{800, 800}); e == nil || sent {
		t.Fatal("DPI write")
	}
	if _, sent, e := setMouseRate(d, 125); e == nil || sent {
		t.Fatal("rate write")
	}
	if calls != 1 || !deviceFeatures(d).DPIReadOnly || deviceName(d) != "赛睿 Aerox 3 Wireless" {
		t.Fatal("unexpected capability")
	}
}

func TestRazerAddedDevices(t *testing.T) {
	for pid, max := range map[uint16]int{0xda: 26000, 0xdb: 26000, 0xde: 35000, 0xdf: 35000, 0xe0: 18000, 0xe5: 50000, 0xe6: 50000} {
		m, c := models[pid], mouseCapabilities[pid]
		if !m.Battery || m.TID != 0x1f || m.NoCharge != (pid == 0xe0) || c.MaxDPI != max || c.DPITID != 0x1f || len(c.PollRates) < 3 || c.PollV2 != (pid >= 0xe5) || c.PollDualWrite != c.PollV2 {
			t.Errorf("PID %04x", pid)
		}
	}
	if !isMousePID(0x5f) || hasMouseCommands(0x5f) {
		t.Fatal("legacy device")
	}
	for _, path := range []string{"hid#vid_1532&pid_00e5&mi_00#1", "hid#vid_1532&pid_00e5&mi_030#1", "hid#vid_1532&pid_00e5#mi_03"} {
		if razerInterface(0xe5, path) {
			t.Fatal(path)
		}
	}
	if !razerInterface(0xe6, "HID#VID_1532&PID_00E6&MI_03&Col01#1") {
		t.Fatal("Viper V4")
	}
}
