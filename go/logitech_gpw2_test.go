package main

import (
	"encoding/binary"
	"errors"
	"testing"
	"time"
)

// 模拟格式 4 的 GPW2，所有写入都只发生在内存中。
type gpw2Sim struct {
	*logiSimulator
	active, sector    byte
	slots             [5]uint16
	ignore            bool
	changes, switches int
}

func gpw2TestMouse() *gpw2Sim {
	s := &gpw2Sim{logiSimulator: newLogiSimulator(false), active: 1, sector: 1, slots: [5]uint16{400, 800, 1600, 3200, 6400}}
	s.features[0x8100] = 25
	s.onboard = 1
	return s
}
func (s *gpw2Sim) Exchange(q []byte, match func([]byte) bool, timeout time.Duration) ([]byte, error) {
	if q[2] != 25 {
		b, err := s.logiSimulator.Exchange(q, match, timeout)
		if err == nil && q[2] == 5 {
			copy(b[11:15], []byte{0xc0, 0x94, 0x40, 0x93})
		}
		return b, err
	}
	r := make([]byte, 20)
	copy(r, q[:4])
	r[0] = 0x11
	p := r[4:]
	switch q[3] & 0xf0 {
	case 0:
		copy(p, []byte{1, 4, 1, 5, 1, 5, 16, 0, 255})
	case 0x20:
		p[0] = s.onboard
	case 0x10:
		s.switches++
		if !s.ignore {
			s.onboard = q[4]
		}
	case 0x40:
		p[1] = s.sector
	case 0x50:
		if q[4] != 0 || q[5] != s.sector || q[6] != 0 || q[7] != 0 {
			return nil, errFrame
		}
		for i, value := range s.slots {
			binary.LittleEndian.PutUint16(p[3+i*2:], value)
		}
	case 0xb0:
		p[0] = s.active
	case 0xc0:
		s.changes++
		if !s.ignore {
			s.active = q[4]
			v := int(s.slots[s.active])
			s.dpi = dpiValue{v, v}
		}
	default:
		panic("unexpected profile operation")
	}
	if !match(r) {
		return nil, errFrame
	}
	return r, nil
}
func (s *gpw2Sim) probe(t *testing.T) *logitechMouse {
	t.Helper()
	m, err := probeLogitech(s, 1)
	if err != nil {
		t.Fatal(err)
	}
	m.prepareGPW2()
	return m
}
func TestGPW2BoardAndHost(t *testing.T) {
	s := gpw2TestMouse()
	m := s.probe(t)
	if f := m.Features(); f.ControlMode != "onboard" || f.DPIReadOnly || len(f.DPIRanges) != 5 || !f.RateReadOnly {
		t.Fatal(f)
	}
	if _, _, e := m.SetDPI(dpiValue{850, 850}); e == nil || s.switches+s.changes != 0 {
		t.Fatal("custom value changed onboard mode")
	}
	if got, changed, e := m.SetDPI(dpiValue{1600, 1600}); e != nil || !changed || got.X != 1600 || s.active != 2 || s.changes != 1 || s.switches != 0 || s.writes != 0 {
		t.Fatal(got, changed, e)
	}
	if _, changed, e := m.SetDPI(dpiValue{1600, 1600}); e != nil || changed || s.changes != 1 {
		t.Fatal("duplicate write")
	}
	if err := m.changeGPW2Mode(2); err != nil || s.switches != 1 {
		t.Fatal(err)
	}
	m = s.probe(t)
	if m.Features().ControlMode != "host" {
		t.Fatal("host mode missing")
	}
	if got, _, e := m.SetDPI(dpiValue{850, 850}); e != nil || got.X != 850 || s.writes != 1 {
		t.Fatal(e)
	}
	if e := m.changeGPW2Mode(1); e != nil || s.onboard != 1 || s.switches != 2 {
		t.Fatal(e)
	}
}
func TestGPW2RecheckFailures(t *testing.T) {
	for i := 0; i < 6; i++ {
		s := gpw2TestMouse()
		m := s.probe(t)
		switch i {
		case 0:
			s.unit++
		case 1:
			s.sector++
		case 2:
			s.slots[1] = 900
		case 3:
			s.active = 0
		case 4:
			s.onboard = 2
		case 5:
			s.ignore = true
		}
		if _, _, err := m.SetDPI(dpiValue{1600, 1600}); err == nil || s.switches != 0 || (i < 5 && s.changes != 0) || (i == 5 && s.changes != 1) {
			t.Fatal(i, err)
		}
	}
	s := gpw2TestMouse()
	m := s.probe(t)
	s.unit++
	if err := m.changeGPW2Mode(2); err == nil || s.switches != 0 {
		t.Fatal("identity change ignored")
	}
	if err := m.changeGPW2Mode(3); !errors.Is(err, errUnsupported) {
		t.Fatal("invalid mode")
	}
}
