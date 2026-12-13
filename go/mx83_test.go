package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
)

type fakeMX struct {
	tables       map[byte][]byte
	write        []byte
	fail, ignore byte
	session      bool
}

func newFakeMX() *fakeMX {
	m := &fakeMX{tables: map[byte][]byte{
		3: {0xaa, 0x55, 0, 0, 3, 128, 8}, 5: make([]byte, 3*64), 7: make([]byte, 378), 8: make([]byte, 3*384), 0x14: make([]byte, 3*1024), 0x0a: make([]byte, 3*384),
	}}
	m.tables[5][0] = 2
	for i, v := range mxDefaults {
		copy(m.tables[7][3*i:], []byte{byte(v >> 16), byte(v >> 8), byte(v)})
	}
	for i := 0; i < 3; i++ {
		copy(m.tables[5][i*64+1:], []byte{[]byte{5, 8, 3}[i], 4, 2, 0, 1, 0, 0, 255})
		m.tables[5][i*64+0x35] = 6
		m.tables[5][i*64+0x36] = 5
		copy(m.tables[8][i*384:], m.tables[7])
	}
	return m
}
func (m *fakeMX) reply(q [64]byte) ([]byte, error) {
	r := q
	cmd, n, off := q[3], int(q[4]), int(binary.LittleEndian.Uint16(q[5:]))
	var sum uint16
	for _, v := range q[3:] {
		sum += uint16(v)
	}
	if q[0] != 4 || uint16(sum) != binary.LittleEndian.Uint16(q[1:]) || n > 24 {
		return nil, errors.New("invalid frame")
	}
	if cmd == 1 || cmd == 2 || cmd == 6 || cmd == 9 || cmd == 0x15 || cmd == 0xb {
		m.write = append(m.write, cmd)
	}
	if cmd == m.fail {
		return nil, errors.New("offline")
	}
	switch cmd {
	case 1, 2:
		if m.session == (cmd == 1) || n != 0 || off != 0 || q[7] != 0 {
			return nil, errors.New("bad session")
		}
		m.session = cmd == 1
	case 6, 9, 0x15, 0x0b:
		if q[7] != 0x55 || !m.session {
			return nil, errors.New("bad write")
		}
		if cmd != m.ignore {
			copy(m.tables[cmd-1][off:off+n], q[8:8+n])
		}
		if cmd == 0x0b {
			r[3] = 0xaa
		}
	case 3, 5, 7, 8, 0x14, 0x0a:
		if m.session || q[7] != 0 || !bytes.Equal(q[8:], make([]byte, 56)) {
			return nil, errors.New("bad read")
		}
		copy(r[8:], m.tables[cmd][off:off+n])
	default:
		return nil, errors.New("unexpected command")
	}
	return r[:], nil
}
func (m *fakeMX) run(t *testing.T, c keyboardCommand) keyboardState {
	t.Helper()
	s, e := mxTransport(m.reply).manage(c)
	if e != nil {
		t.Fatal(c.Op, e)
	}
	return s
}
func TestMX83OnboardOperations(t *testing.T) {
	m := newFakeMX()
	s := m.run(t, keyboardCommand{Op: "read"})
	if len(m.write) != 0 || s.Active != 3 || s.Profiles[2].Rate != 4000 || s.Keys[104] != mxFnValue || s.Keys[12] != 0x200004 || s.MacroLocked {
		t.Fatal("read mismatch")
	}
	before := s
	l := s.Profiles[2].Light
	l.Effect = 8
	l.RGB = [3]byte{1, 2, 3}
	l.On = false
	l.Speed = 1
	s = m.run(t, keyboardCommand{Op: "light", Profile: 3, Light: &l, Revision: s.Revision})
	if s.Profiles[2].Light != l || !slices.Equal(m.write, []byte{1, 6, 6, 2}) {
		t.Fatal("lighting mismatch")
	}
	s = m.run(t, keyboardCommand{Op: "rate", Profile: 3, Rate: 125, Revision: s.Revision})
	if s.Profiles[2].Rate != 125 || m.tables[5][0xb5] != 6 || s.Profiles[1] != before.Profiles[1] || s.Profiles[0] != before.Profiles[0] {
		t.Fatal("wrong profile or rate")
	}
	bind := func(slot, target, mods int) {
		s = m.run(t, keyboardCommand{Op: "bind", Profile: s.Active, Revision: s.Revision, Bind: &keyboardBind{Slot: slot, Target: target, Mods: mods}})
	}
	bind(3, 12, 1)
	if s.Keys[3] != 0x200104 {
		t.Fatal("Ctrl+A")
	}
	bind(3, -1, 0)
	if s.Keys[3] != 0x200039 {
		t.Fatal("default caps")
	}
	bind(3, mxFn, 0)
	bind(mxFn, 5, 0)
	if s.Keys[mxFn] != 0x200100 || s.Keys[3] != mxFnValue {
		t.Fatal("fn relocation")
	}
	s = m.run(t, keyboardCommand{Op: "restoreKeys", Profile: 3, Revision: s.Revision})
	if s.Keys != before.Keys || s.Profiles[2].Light != l {
		t.Fatal("restore touched other settings")
	}
	s = m.run(t, keyboardCommand{Op: "switch", Profile: 1, Revision: s.Revision})
	if s.Active != 1 || s.Profiles[2].Rate != 125 {
		t.Fatal("switch")
	}
}
func TestMX83Colors(t *testing.T) {
	m := newFakeMX()
	s := m.run(t, keyboardCommand{Op: "read"})
	colors := s.Colors
	colors[12], colors[30] = 0x2365fd, 0x123456
	l := s.Profiles[2].Light
	l.Effect = 4
	c := keyboardCommand{Op: "light", Light: &l, Profile: 3, Revision: s.Revision, Colors: colors[:]}
	s = m.run(t, c)
	if s.Colors != colors || !slices.Equal(m.write, []byte{1, 11, 11, 6, 2}) || !bytes.Equal(m.tables[0xa][:768], make([]byte, 768)) {
		t.Fatal("color scope")
	}
	c.Revision = s.Revision
	c.Colors[125] = 0xff0000
	if _, err := s.plan(c); err == nil {
		t.Fatal("reserved color")
	}
	if c.Colors = c.Colors[:125]; c.valid() {
		t.Fatal("short color table")
	}
	q := mxRequest(11, 0x324, 3, []byte{0x23, 0x65, 0xfd})
	r := q
	r[3] = 0xaa
	r[8] ^= 1
	if mxMatches(q, r[:]) {
		t.Fatal("accepted mismatched color acknowledgement")
	}
}

func TestMX83Macro(t *testing.T) {
	m := newFakeMX()
	s := m.run(t, keyboardCommand{Op: "read"})
	steps := []macroEvent{{1, true, 224}, {10, true, 4}, {25, false, 4}, {10, false, 224}}
	bind := func(slot int) {
		s = m.run(t, keyboardCommand{Op: "bind", Profile: 3, Revision: s.Revision, Bind: &keyboardBind{Slot: slot, Target: -1, Steps: steps}})
	}
	bind(3)
	if s.Keys[3] != 0x700000 || len(s.Macros) != 1 || !slices.Equal(s.Macros[0], steps) {
		t.Fatal("macro missing")
	}
	if !slices.Equal(m.tables[0x14][0x800:0x806], []byte{0xaa, 0x55, 38, 0, 1, 0}) || !slices.Equal(m.tables[0x14][0x816:0x81e], []byte{1, 0, 0x89, 1, 10, 0, 0x8a, 4}) {
		t.Fatal("unexpected table encoding")
	}
	steps = []macroEvent{{1, true, 5}, {1, false, 5}}
	bind(12)
	if len(s.Macros) != 2 || s.Keys[12] != 0x700100 || s.Macros[0][1].Key != 4 {
		t.Fatal("other macro changed")
	}
	steps[0].Key = 7
	steps[1].Key = 7
	bind(12)
	if len(s.Macros) != 2 || s.Macros[1][1].Key != 7 {
		t.Fatal("edit failed")
	}
	m.tables[0x14][0x810] = 255
	s = m.run(t, keyboardCommand{Op: "read"})
	if !s.MacroLocked {
		t.Fatal("foreign macro not protected")
	}
	if _, e := s.plan(keyboardCommand{Op: "bind", Profile: 3, Revision: s.Revision, Bind: &keyboardBind{Slot: 3, Target: -1, Steps: steps}}); e == nil {
		t.Fatal("overwrote foreign macro")
	}
	for _, events := range [][]macroEvent{nil, {{1, true, 4}, {1, true, 4}}, {{0, true, 4}, {1, false, 4}}, {{1, true, 255}, {1, false, 255}}, {{1, true, 5}, {1, false, 4}}} {
		if validMacro(events) {
			t.Fatal(events)
		}
	}
}
func TestMX83RefusesUnsafeChanges(t *testing.T) {
	for _, bad := range []func(m *fakeMX, c *keyboardCommand){
		func(m *fakeMX, c *keyboardCommand) { c.Bind.Slot = 104 },
		func(m *fakeMX, c *keyboardCommand) { c.Bind.Target = 123 },
		func(m *fakeMX, c *keyboardCommand) { c.Bind.Mods = 256 },
		func(m *fakeMX, c *keyboardCommand) { c.Profile = 1 },
		func(m *fakeMX, c *keyboardCommand) { c.Op = "reset" },
		func(m *fakeMX, c *keyboardCommand) { m.tables[5][0] = 1 },
		func(m *fakeMX, c *keyboardCommand) { m.tables[5][0xb6] = 6 },
		func(m *fakeMX, c *keyboardCommand) { m.tables[7][2] = 0 },
		func(m *fakeMX, c *keyboardCommand) { m.tables[3][5] = 0 },
		func(m *fakeMX, c *keyboardCommand) { m.tables[8][768+36] = 3 },
	} {
		m := newFakeMX()
		s := m.run(t, keyboardCommand{Op: "read"})
		c := keyboardCommand{Op: "bind", Profile: 3, Revision: s.Revision, Bind: &keyboardBind{Slot: 3, Target: 12}}
		bad(m, &c)
		if _, err := mxTransport(m.reply).manage(c); err == nil || len(m.write) != 0 {
			t.Fatal("unsafe write")
		}
	}
	for _, fail := range []bool{false, true} {
		m := newFakeMX()
		s := m.run(t, keyboardCommand{Op: "read"})
		if fail {
			m.fail = 6
		} else {
			m.ignore = 6
		}
		if _, err := mxTransport(m.reply).manage(keyboardCommand{Op: "rate", Profile: 3, Revision: s.Revision, Rate: 500}); err == nil || !slices.Equal(m.write, []byte{1, 6, 2}) {
			t.Fatal("false positive or session left open")
		}
	}
}
func TestMX83Bridge(t *testing.T) {
	m := newFakeMX()
	k := newCherryKeyboard("kbd", mx83PID, nil)
	k.Backend.(*cherryKeyboard).manage = mxTransport(m.reply).manage
	list := []device{k}
	s := newGUIService(func() ([]device, error) { return list, nil })
	defer s.Close()
	r := desktopRequest{ID: "n", Token: strings.Repeat("a", 64), DeviceID: k.ID, Action: "keyboard", Keyboard: &keyboardCommand{Op: "read"}}
	decode := func() error { raw, _ := json.Marshal(r); _, e := decodeDesktopRequest(string(raw), r.Token); return e }
	if decode() != nil || executeDesktopRequest(s, r).Error != "" {
		t.Fatal("keyboard bridge")
	}
	list = append(list, k)
	if executeDesktopRequest(s, r).Error == "" {
		t.Fatal("duplicate device")
	}
	r.Action = "setRate"
	r.Rate = 500
	if decode() == nil {
		t.Fatal("mixed keyboard/mouse")
	}
	r.Action = "keyboard"
	r.Rate = 0
	r.Keyboard = &keyboardCommand{Op: "rate", Profile: 1, Revision: strings.Repeat("a", 64), Rate: 8000}
	if decode() == nil {
		t.Fatal("wired rate accepted")
	}
}
