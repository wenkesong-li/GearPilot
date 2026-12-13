package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestCherryStatusFrames(t *testing.T) {
	q := cherryPowerRequest()
	if !bytes.Equal(q[:7], []byte{4, 32, 0, 26, 6, 0, 0}) || !bytes.Equal(q[7:], make([]byte, 57)) {
		t.Fatal("unexpected power query")
	}
	for _, tc := range []struct {
		pct, state byte
		charging   bool
	}{{44, 0, false}, {100, 1, true}, {0, 2, true}} {
		r := q
		r[8], r[9] = tc.pct, tc.state
		b, err := parseCherryPower(r[:])
		if err != nil || b.Percent != int(tc.pct) || !b.ChargeKnown || b.Charging != tc.charging {
			t.Fatal(tc, err)
		}
	}
	if _, err := parseCherryPower(q[:10]); err == nil {
		t.Fatal("truncated response")
	}
	for offset, value := range map[int]byte{0: 1, 1: 4, 2: 1, 3: 0x1b, 4: 1, 5: 4, 6: 3, 7: 255, 8: 101, 9: 3} {
		r := q
		r[offset] = value
		if _, err := parseCherryPower(r[:]); err == nil {
			t.Fatal("invalid power frame", offset)
		}
	}
}

func TestCherryKeyboardReadOnly(t *testing.T) {
	calls := 0
	k := newCherryKeyboard("keyboard", 0x01db, func() (reading, error) {
		calls++
		return reading{Percent: 44, ChargeKnown: true}, nil
	})
	s := newGUIService(func() ([]device, error) { return []device{k}, nil })
	defer s.Close()
	snap, err := s.Scan()
	if err != nil || len(snap.Devices) != 1 {
		t.Fatal("keyboard scan failed", err)
	}
	d := snap.Devices[0]
	if d.Kind != "keyboard" || d.Vendor != "cherry" || d.Status != "online" || d.Battery.Percent == nil || *d.Battery.Percent != 44 || d.DPI.X != nil || d.Rate.Hz != nil || !d.Capabilities.DPIReadOnly || !d.Capabilities.RateReadOnly {
		t.Fatal("invalid keyboard result")
	}
	if _, err := s.SetDPI(k.ID, 800, 800); err == nil {
		t.Fatal("unexpected DPI write")
	}
	if _, err := s.SetRate(k.ID, 500); err == nil {
		t.Fatal("unexpected rate write")
	}
	if _, err := s.restoreProfile(k.ID, profileValues{X: 800, Y: 800}); err == nil {
		t.Fatal("unexpected profile restore")
	}
	if calls != 1 {
		t.Fatalf("unexpected keyboard requests: %d", calls)
	}
	var m batteryMonitor
	m.update([]guiDevice{{ID: "mouse", Name: "GPW2", Status: "online", Battery: guiBattery{Percent: guiInt(81)}}, d})
	rows := m.indicators()
	if len(rows) != 2 || rows[1].short != "MX 8.3" || !strings.Contains(indicatorTip(rows), "44%") {
		t.Fatal(rows)
	}
	sleeping := guiReadDevice(newCherryKeyboard("keyboard", 0x01db, func() (reading, error) { return reading{}, errors.New("休眠") }))
	if sleeping.Battery.Percent != nil || sleeping.Status != "unavailable" || sleeping.Battery.Error == "" {
		t.Fatal("invalid offline state")
	}
}
