//go:build windows

package main

import (
	"os"
	"testing"
)

func TestCherryDescriptorBoundary(t *testing.T) {
	control := hidCaps{UsagePage: 0xff1c, Usage: 0x92, InputLength: 64, OutputLength: 64}
	for pid := range cherryKeyboards {
		if !cherryPowerLayout(pid, control, true, true) {
			t.Fatal("known layout rejected")
		}
	}
	if cherryPowerLayout(0xffff, control, true, true) || cherryPowerLayout(0x01db, control, true, false) || cherryPowerLayout(0x01db, control, false, true) {
		t.Fatal("invalid layout accepted")
	}
	for _, c := range []hidCaps{
		{UsagePage: 1, Usage: 6, InputLength: 64, OutputLength: 64},
		{UsagePage: 0xff0b, Usage: 0x104, InputLength: 61, OutputLength: 61},
		{UsagePage: 0xff1c, Usage: 0x92, InputLength: 63, OutputLength: 64},
		{UsagePage: 0xff1c, Usage: 0x92, InputLength: 64, OutputLength: 65},
	} {
		if cherryPowerLayout(0x01db, c, true, true) {
			t.Fatal("unexpected interface accepted")
		}
	}
	g := cherryGroup{pid: 0x01db, paths: []string{"first", "second"}}
	if _, err := g.readPower(); err == nil {
		t.Fatal("ambiguous power interfaces")
	}
}

func TestCherryMX83ReadOnly(t *testing.T) {
	if os.Getenv("CHERRY_MX83_TEST") != "1" {
		t.Skip("requires an awake MX 8.3 dongle")
	}
	service := newGUIService(discoverDesktopDevices)
	defer service.Close()
	snapshot, err := service.Scan()
	if err != nil {
		t.Fatal("cannot scan devices")
	}
	count := 0
	for _, d := range snapshot.Devices {
		if d.VID != cherryVID || d.PID != 0x01db {
			continue
		}
		count++
		if d.Kind != "keyboard" || d.Status != "online" || d.Battery.Percent == nil || d.Battery.Charging == nil {
			t.Fatal("MX 8.3 power unavailable", d.Battery.Error)
		}
		t.Logf("MX 8.3 %d%% charging=%t", *d.Battery.Percent, *d.Battery.Charging)
		state, err := service.keyboard(d.ID, keyboardCommand{Op: "read"})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("MX 8.3 profile=%d wireless=%dHz", state.Active, state.Profiles[state.Active-1].Rate)
	}
	if count != 1 {
		t.Fatalf("expected one MX 8.3 keyboard, got %d", count)
	}
}
