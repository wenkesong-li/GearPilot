package main

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

func historyService(t *testing.T, b *guiBackendFixture) *guiService {
	t.Helper()
	s := newGUIService(func() ([]device, error) { return []device{guiFixtureDevice("one", b)}, nil })
	s.profileDir = t.TempDir()
	return s
}

func TestHistoryNotesRestoreAndIsolation(t *testing.T) {
	b := guiUsableBackend()
	b.caps.SeparateAxes = true
	b.dpi.Y = 900
	s := historyService(t, b)
	target := profileValues{800, 900, 1000}
	r := desktopRequest{Action: "saveProfile", DeviceID: "one", Profile: &profileCommand{target, "  办公  "}}
	if _, err := s.editHistory(r); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetDPI("one", 1600, 1600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetRate("one", 500); err != nil {
		t.Fatal(err)
	}
	s2 := historyService(t, b)
	s2.profileDir = s.profileDir
	h, err := s2.readHistory("one")
	if err != nil || len(h) != 3 || h[2].Note != "办公" || h[0].Rate != 500 || h[1].X != 1600 {
		t.Fatalf("%v %+v", err, h)
	}
	if _, err = s2.restoreProfile("two", target); err == nil {
		t.Fatal("cross-device restore")
	}
	if _, err = s2.restoreProfile("one", profileValues{200, 200, 500}); err == nil {
		t.Fatal("unrecorded restore")
	}
	r.Action = "editProfile"
	r.Profile.Note = "绘图"
	if _, err = s2.editHistory(r); err != nil {
		t.Fatal(err)
	}
	got, err := s2.restoreProfile("one", target)
	if err != nil || !got.Changed || valuesOf(got.Device) != target {
		t.Fatalf("%v %+v", err, got)
	}
	if _, err = s2.restoreProfile("one", target); err != nil || b.dpiCalls != 2 || b.rateCalls != 2 {
		t.Fatal("unexpected repeat write", err)
	}
	h, err = s2.readHistory("one")
	if err != nil || h[0].Note != "绘图" || len(h) != 3 {
		t.Fatal(h, err)
	}
	r.Action = "deleteProfile"
	h, err = s2.editHistory(r)
	if err != nil || h.find(target) >= 0 {
		t.Fatal(h, err)
	}
}

func TestHistoryLimitAndInvalidFile(t *testing.T) {
	s := historyService(t, guiUsableBackend())
	note := "常用"
	if err := s.remember("one", profileValues{800, 800, 0}, &note); err != nil {
		t.Fatal(err)
	}
	for x := 1000; x < 1040; x++ {
		if err := s.remember("one", profileValues{x, x, 0}, nil); err != nil {
			t.Fatal(err)
		}
	}
	h, err := s.readHistory("one")
	if err != nil || len(h) != 31 || h[30].Note != note {
		t.Fatal(len(h), err)
	}
	if err = os.WriteFile(s.profilePath("one"), []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = s.remember("one", profileValues{0, 0, 500}, nil); err == nil {
		t.Fatal("overwrote unreadable history")
	}
}

type rateFailure struct{ *guiBackendFixture }

func (b rateFailure) SetRate(int) (int, bool, error) {
	b.rateCalls++
	return 0, false, errors.New("设备超时")
}

func TestRestorePreflightAndPartialWrite(t *testing.T) {
	b := guiUsableBackend()
	s := historyService(t, b)
	target := profileValues{1600, 1600, 500}
	if err := s.remember("one", target, nil); err != nil {
		t.Fatal(err)
	}
	b.caps.RateReadOnly = true
	if _, err := s.restoreProfile("one", target); err == nil || b.dpiCalls != 0 {
		t.Fatal("wrote before validating rate")
	}
	b.caps.RateReadOnly = false
	s.enumerate = func() ([]device, error) {
		d := guiFixtureDevice("one", b)
		d.Backend = rateFailure{b}
		return []device{d}, nil
	}
	_, err := s.restoreProfile("one", target)
	if err == nil || !strings.Contains(err.Error(), "DPI 已恢复") || b.dpiCalls != 1 || b.rateCalls != 1 {
		t.Fatal(err)
	}
	h, err := s.readHistory("one")
	if err != nil || h.find(profileValues{800, 800, 1000}) < 0 {
		t.Fatal("missing backup", err)
	}
}

func TestProfileBridge(t *testing.T) {
	r := desktopRequest{ID: "sample", Token: strings.Repeat("a", 64), DeviceID: "one", Action: "saveProfile", Profile: &profileCommand{profileValues{800, 800, 1000}, "游戏"}}
	check := func(expected bool) {
		raw, _ := json.Marshal(r)
		got, err := decodeDesktopRequest(string(raw), r.Token)
		if (err == nil) != expected {
			t.Fatal("incorrect validation", err)
		}
		if expected && *got.Profile != *r.Profile {
			t.Fatal("bad decode")
		}
	}
	check(true)
	r.Profile.Note = strings.Repeat("甲", 81)
	check(false)
	r.Profile.Note = ""
	r.Profile.Y = 0
	check(false)
	r.Profile.Y = 800
	r.Action = "restoreProfile"
	check(true)
	r.Action = "setDPI"
	r.X, r.Y = 100, 100
	check(false)
}
