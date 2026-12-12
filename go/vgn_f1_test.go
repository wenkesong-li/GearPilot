package main

import (
	"bytes"
	"errors"
	"testing"
)

type f1Sim struct {
	active                byte
	levels                [4]int
	writes                [][]byte
	corrupt, ignore, fail bool
}

func (s *f1Sim) read(q []byte, match func([]byte) bool) ([]byte, error) {
	if !validExtraQuery(compXF2, q) || q[1] != 8 || match(q) {
		return nil, errFrame
	}
	b := append([]byte(nil), q...)
	if q[4] == 0 {
		copy(b[6:], []byte{1, 84, 4, 81, s.active, 0x55 - s.active})
	} else {
		copy(b[6:], f1Encode(s.levels[(q[4]-12)/4]))
		if s.corrupt {
			b[7]++
		}
	}
	b[16] = 0x55 - sumBytes(b[:16])
	if !match(b) {
		return nil, errFrame
	}
	return b, nil
}
func (s *f1Sim) write(q []byte) error {
	if len(q) != 17 || q[1] != 7 || sumBytes(q) != 0x55 || validExtraQuery(compXF2, q) {
		return errFrame
	}
	s.writes = append(s.writes, q)
	if s.fail {
		return errors.New("test timeout")
	}
	if s.ignore {
		return nil
	}
	if q[4] == 4 {
		s.active = q[6]
	} else {
		if q[4] != 12+4*s.active || q[5] != 4 || sumBytes(q[6:10]) != 0x55 {
			return errFrame
		}
		s.levels[s.active] = (int(q[6]) + 1 + int(q[8]>>2&3)*256) * 50
	}
	return nil
}
func (s *f1Sim) open(t *testing.T) *f1ProMouse {
	t.Helper()
	m, err := newF1Mouse(&mouseSnapshot{}, s.read, s.write, func() error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	return m
}
func TestF1ProDPI(t *testing.T) {
	for _, pid := range []uint16{0xf502, 0xf503, 0xf505, 0xf506, 0xfb56, 0xfa7c} {
		if isF1Pro(usbID{0x3554, pid}) != (pid == 0xf502 || pid == 0xf503) || isF1Pro(usbID{0x391d, pid}) {
			t.Fatal(pid)
		}
	}
	s := &f1Sim{active: 1, levels: [4]int{400, 800, 1600, 3200}}
	m := s.open(t)
	if got, _ := m.ReadDPI(); got.X != 800 || m.Features().DPIReadOnly {
		t.Fatal(got)
	}
	if _, changed, e := m.SetDPI(dpiValue{1600, 1600}); e != nil || !changed || s.active != 2 || len(s.writes) != 1 {
		t.Fatal(e)
	}
	if !bytes.Equal(s.writes[0], []byte{8, 7, 0, 0, 4, 2, 2, 0x53, 0, 0, 0, 0, 0, 0, 0, 0, 0xeb}) {
		t.Fatalf("%x", s.writes)
	}
	for _, v := range []int{100, 850, 12800, 12850, 26000} {
		got, changed, e := m.SetDPI(dpiValue{v, v})
		if e != nil || !changed || got.X != v || s.levels != [4]int{400, 800, v, 3200} {
			t.Fatal(v, e)
		}
	}
	if _, changed, e := m.SetDPI(dpiValue{26000, 26000}); changed || e != nil || len(s.writes) != 6 {
		t.Fatal("duplicate write")
	}
	for _, v := range []dpiValue{{0, 0}, {120, 120}, {900, 950}, {26050, 26050}} {
		if _, _, e := m.SetDPI(v); e == nil || len(s.writes) != 6 {
			t.Fatal(v)
		}
	}
	m.Close()
	if _, _, e := m.SetDPI(dpiValue{800, 800}); e == nil {
		t.Fatal("closed")
	}
}
func TestF1ProRejectStaleAndNoRetry(t *testing.T) {
	for i := 0; i < 5; i++ {
		s := &f1Sim{active: 1, levels: [4]int{800, 1200, 1600, 3200}}
		m := s.open(t)
		switch i {
		case 0:
			s.active = 3
		case 1:
			s.levels[0] = 400
		case 2:
			s.corrupt = true
		case 3:
			s.ignore = true
		case 4:
			s.fail = true
		}
		if _, _, e := m.SetDPI(dpiValue{800, 800}); e == nil || (i < 3 && len(s.writes) > 0) || (i >= 3 && len(s.writes) != 1) {
			t.Fatal(i, e)
		}
	}
}
