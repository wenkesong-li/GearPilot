package main

import (
	"testing"
	"time"
)

func TestGPWDisplayAliases(t *testing.T) {
	for name, pid := range map[string]uint16{"G PRO Wireless": 0xc088, "Logitech PRO X SUPERLIGHT": 0xc094, "PRO-X Superlight 2": 0xc09b, "G PRO X SUPERLIGHT 2 DEX": 0xc0a0, "PRO X SUPERLIGHT 2c": 0xc09f, "G PRO 2 LIGHTSPEED": 0xc09a, "PRO X2 SUPERSTRIIKE": 0xc0a8} {
		m := logitechMouse{Name: name}
		if m.gamingName(0xc547, 0) != logitechWiredNames[pid] || m.gpwModeModel() != 0 {
			t.Fatal(name)
		}
	}
}

func TestGPWWakeFromPairedSlot(t *testing.T) {
	sim := gpw2TestMouse()
	awake := false
	serial := byte(4)
	tr := logiTransportFunc(func(q []byte, match func([]byte) bool, d time.Duration) ([]byte, error) {
		if q[2] == 0x83 {
			r := make([]byte, 20)
			copy(r, q[:5])
			r[0] = 0x11
			switch q[4] {
			case 0x20:
				r[7], r[8], r[11] = 0x40, 0x93, 2
			case 0x30:
				copy(r[5:], []byte{1, 2, 3, serial})
			case 0x40:
				r[5] = 3
				copy(r[6:], "PRO")
			default:
				t.Fatalf("unexpected selector %X", q)
			}
			if !match(r) {
				t.Fatal("register mismatch")
			}
			return r, nil
		}
		if !awake || q[0] != 0x11 {
			return []byte{0x10, 1, 0x8f, q[2], q[3], 8, 0}, nil
		}
		return sim.Exchange(q, match, d)
	})
	probe := func() guiDevice {
		ds := probeLogitechGroup(&logitechHIDGroup{id: "rx", pid: 0xc547}, receiverInfo{Family: "lightspeed", Slots: 1}, true, tr)
		if len(ds) != 1 {
			t.Fatal(len(ds))
		}
		return guiReadDevice(ds[0])
	}
	var mon batteryMonitor
	sleeping := probe()
	if sleeping.Status != "unavailable" || !sleeping.Capabilities.DPIReadOnly || sleeping.Battery.Percent != nil {
		t.Fatal(sleeping)
	}
	mon.update([]guiDevice{sleeping})
	awake = true
	serial = 5
	other := probe()
	if other.Status != "online" || mon.update([]guiDevice{other}) != nil {
		t.Fatal("repaired mouse selected", other)
	}
	serial = 4
	same := probe()
	if same.pairingID != sleeping.ID || same.ID == sleeping.ID {
		t.Fatal("missing pairing identity")
	}
	if mon.update([]guiDevice{same, same}) != nil {
		t.Fatal("ambiguous selection")
	}
	if change := mon.update([]guiDevice{same}); change == nil || change.From != sleeping.ID || change.To != same.ID {
		t.Fatal("selection not restored", change)
	}
	if mon.canResume(desktopRequest{Action: "setDPI", DeviceID: sleeping.ID}) || sim.writes+sim.switches+sim.changes != 0 {
		t.Fatal("stale action accepted")
	}
}

func TestGPWModeFamilies(t *testing.T) {
	for _, tc := range []struct {
		pid, wpid uint16
		extended  bool
	}{
		{0xc088, 0x4079, false}, {0xc09a, 0, false}, {0xc09f, 0, true}, {0xc0a0, 0x40b8, true},
	} {
		s := gpw2TestMouse()
		s.logiSimulator = newLogiSimulator(tc.extended)
		s.features[0x8100], s.onboard = 25, 1
		tr := logiTransportFunc(func(q []byte, match func([]byte) bool, d time.Duration) ([]byte, error) {
			if q[2] == 25 && q[3]&0xf0 != 0x20 && q[3]&0xf0 != 0x10 {
				t.Fatal("accessed GPW2 board on different model")
			}
			if tc.pid == 0xc088 && q[1] == 1 {
				return nil, errAsleep
			}
			r, e := s.Exchange(q, match, d)
			if e == nil && q[2] == 5 {
				copy(r[11:15], []byte{byte(tc.pid >> 8), byte(tc.pid), byte(tc.wpid >> 8), byte(tc.wpid)})
			}
			return r, e
		})
		probe := func() *logitechMouse {
			ds := probeLogitechGroup(&logitechHIDGroup{id: "test", pid: tc.pid}, receiverInfo{}, false, tr)
			if len(ds) != 1 || ds[0].Backend == nil {
				t.Fatalf("discovery %x", tc.pid)
			}
			return ds[0].Backend.(*logitechMouse)
		}
		m := probe()
		if m.features.ControlMode != "onboard" || !m.features.DPIReadOnly || m.gpw2 != nil || s.switches != 0 {
			t.Fatal(tc, m.features)
		}
		if e := m.changeGPWMode(2); e != nil {
			t.Fatal(tc, e)
		}
		m = probe()
		if m.features.ControlMode != "host" || m.features.DPIReadOnly || s.switches != 1 {
			t.Fatal(tc, m.features)
		}
		if _, changed, e := m.SetDPI(dpiValue{900, 900}); e != nil || !changed {
			t.Fatal(tc, e)
		}
		if e := m.changeGPWMode(1); e != nil || s.switches != 2 {
			t.Fatal(tc, e)
		}
	}
	for _, m := range []*logitechMouse{{Name: "G PRO Wireless"}, {wiredID: 0xc088, wirelessID: 0x4093, dpiFeature: 0x2201}, {wiredID: 0xc0a8, dpiFeature: 0x2202}} {
		if m.gpwModeModel() != 0 {
			t.Fatal("unsafe model accepted")
		}
	}
}

func TestLogitechFallbackBatteryFeature(t *testing.T) {
	s := newLogiSimulator(false)
	s.failFeature = 0x1004
	s.features[0x1001] = 12
	m, e := probeLogitech(s, 1)
	if e != nil || m.batteryErr != nil || m.batteryFeature != 0x1001 || m.batteryIndex != 12 {
		t.Fatal("secondary battery feature unavailable", e)
	}
}
