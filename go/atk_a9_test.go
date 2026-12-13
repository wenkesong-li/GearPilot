package main

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestA9AirPlusReceiver(t *testing.T) {
	sys := []byte{1, 0x54, 3, 0x52, 1, 0x54}
	stage := []byte{0x3f, 6, 0x3f, 6, 0, 0}
	stage[5] = 0x55 - sumBytes(stage[:5])
	mid := byte(40)
	writes := 0
	ignore := false
	read := func(q []byte, match func([]byte) bool) ([]byte, error) {
		if !a9Allowed(q, false) || match(q) {
			t.Fatalf("bad query %x", q)
		}
		addr := binary.BigEndian.Uint16(q[3:5])
		var b []byte
		switch q[1] {
		case 4:
			b = []byte{8, 4, 0, 0, 0, 2, 100, 0, 0x10, 0xdd, 0, 0, 0, 0, 0, 0, 0xf6}
		case 0x10:
			b = a9Packet(0x10, 0, 2, []byte{1, mid})
		case 8:
			if addr == 0 {
				b = a9Packet(8, 0, 6, sys)
			} else if addr == 0x1b06 {
				b = a9Packet(8, addr, 6, stage)
			} else {
				t.Fatalf("wrong stage %x", addr)
			}
		}
		if !match(b) {
			t.Fatalf("unexpected reply %x", b)
		}
		return b, nil
	}
	write := func(q []byte) error {
		if !a9Allowed(q, true) {
			t.Fatalf("invalid write %x", q)
		}
		writes++
		if !ignore {
			if q[3] == 0 {
				copy(sys[:2], q[6:8])
			} else {
				copy(stage, q[6:12])
			}
		}
		return nil
	}
	k := usbID{0x373b, 0x1278}
	probe := func() device { return probeA9("sim", k, extraMice[k], read, write, func() error { return nil }) }
	d := probe()
	v := guiReadDevice(d)
	if v.Status != "online" || v.Battery.Percent == nil || *v.Battery.Percent != 100 || v.Battery.VoltageMV == nil || *v.Battery.VoltageMV != 4317 || v.DPI.X == nil || *v.DPI.X != 1600 || d.Info.Name != a9AirPlusName || writes != 0 {
		t.Fatal(v)
	}
	if got, ch, e := setMouseDPI(d, dpiValue{800, 1200}); e != nil || !ch || got != (dpiValue{800, 1200}) || !bytes.Equal(stage[:4], []byte{0x1f, 3, 0xaf, 4}) {
		t.Fatal(got, ch, e, stage)
	}
	if got, ch, e := setMouseRate(d, 8000); e != nil || !ch || got != 8000 || !bytes.Equal(sys, []byte{64, 0x15, 3, 0x52, 1, 0x54}) {
		t.Fatal(got, ch, e, sys)
	}
	if _, _, e := setMouseDPI(d, dpiValue{800, 1199}); e == nil || writes != 2 {
		t.Fatal("invalid Y")
	}
	ignore = true
	if _, _, e := setMouseRate(d, 125); e == nil || writes != 3 {
		t.Fatal("accepted unconfirmed rate")
	}
	mid = 31
	if _, _, e := setMouseRate(d, 125); e == nil || writes != 3 {
		t.Fatal("changed mouse")
	}
	for _, other := range []byte{31, 52, 62, 6, 39, 0} {
		mid = other
		v := guiReadDevice(probe())
		if (other == 31 || other == 52) && v.Name != "ATK A9 Mini +" || other == 62 && v.Name != "ATK F1 V3 Ultimate +" {
			t.Fatal(v.Name)
		}
		if v.Name == a9AirPlusName || v.Battery.Percent == nil || !v.Capabilities.DPIReadOnly || !v.Capabilities.RateReadOnly {
			t.Fatal(v)
		}
	}
}
func TestA9WriteBoundaries(t *testing.T) {
	for _, q := range [][]byte{
		nil, a9Packet(7, 0x1b24, 6, []byte{0x1f, 3, 0x1f, 3, 0, 0x11}),
		a9Packet(7, 0, 10, []byte{1, 0x54}), a9Packet(7, 0, 2, []byte{3, 0x52}),
		a9Packet(7, 0x1b00, 6, []byte{0, 0, 0, 0, 0, 0x55}), a9Packet(7, 0x1b06, 6, []byte{1, 2, 3, 4, 0, 1}),
		a9Packet(9, 0, 0, nil), a9Packet(7, 0x70, 2, []byte{1, 0x54}),
	} {
		if a9Allowed(q, true) {
			t.Fatalf("allowed invalid write %x", q)
		}
	}
}
