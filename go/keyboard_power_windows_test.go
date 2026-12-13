package main

import (
	"bytes"
	"testing"
)

func TestKeyboardPowerVariants(t *testing.T) {
	for _, tc := range []struct {
		key               usbID
		name              string
		protocol          powerProtocol
		page, usage, size uint16
		report            byte
	}{
		{usbID{0x320f, 0x5088}, "VGN N75 PRO 2.4G Dongle", vgnEvision, 0xff1c, 0x92, 32, 4},
		{usbID{0x320f, 0x5055}, "VXE V87 RGB", vgnEvision, 0xff1c, 0x92, 64, 4},
		{usbID{0x320f, 0x5088}, "VXE V75X 2.4G Dongle", atkKeyboard, 0xff1c, 0x92, 32, 4},
		{usbID{0x258a, 0x027f}, "VGN V98 PRO V3", vgnBeiying, 0xff02, 2, 20, 19},
		{usbID{0x36b0, 0x3071}, "Rainy75 V2", rainy75Power, 0xff60, 0x61, 257, 0},
		{usbID{0x36b0, 0x3075}, "Rainy75 V2", rainy75Power, 0xff60, 0x61, 257, 0},
	} {
		caps := hidCaps{UsagePage: tc.page, Usage: tc.usage, InputLength: tc.size, OutputLength: tc.size}
		ch, ok := matchPowerLayout(tc.key, "hid#vid_0000&pid_0000&mi_01#test", tc.name, caps, func(k uintptr, id byte) bool { return k < 2 && id == tc.report })
		if !ok || ch.model.protocol != tc.protocol {
			t.Fatal(tc)
		}
		q := powerRequest(tc.protocol, tc.key.pid, tc.report)
		b := make([]byte, tc.size)
		switch tc.protocol {
		case vgnEvision, atkKeyboard:
			if q[3] != 0x1a || (tc.protocol == vgnEvision && (len(q) != 5 || q[4] != 6)) || (tc.protocol == atkKeyboard && len(q) != 4) {
				t.Fatal(q)
			}
			copy(b, q)
			b[8] = 65
			b[1]++
			if _, err := parsePower(tc.protocol, tc.key.pid, q, b); err == nil {
				t.Fatal("stale sequence")
			}
			b[1]--
		case vgnBeiying:
			if q[2] != 1 || q[19] != 0x5e {
				t.Fatal(q)
			}
			copy(b, []byte{19, 0x4a, 1, 0, 0, 65})
		case rainy75Power:
			if !bytes.Equal(q, []byte{0, 0xbe, 0xbb, 4, 0xed}) {
				t.Fatal(q)
			}
			copy(b, []byte{0, 0xbe, 0xbb, 6, 65, 2, 0xed})
		}
		if r, err := parsePower(tc.protocol, tc.key.pid, q, b); err != nil || r.Percent != 65 {
			t.Fatal(tc, r, err)
		}
		if _, err := parsePower(tc.protocol, tc.key.pid, q, b[:len(b)-1]); err == nil {
			t.Fatal("short reply")
		}
	}
}
