package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func classicTestFrames() ([]byte, []byte) {
	info := bytes.Repeat([]byte{0xff}, 21)
	copy(info, []byte{0x11, 0xf9, 0xac, 0xad, 0xef, 0xff, 0xfa, 0xfb, 0xf8, 0xfb, 0xf6, 0xb8, 0xff, 0xb8})
	config := bytes.Repeat([]byte{0xff}, 65)
	config[0], config[1] = 0x12, 0x98
	for i, x := range []byte{0, 0x21, 1, 1, 0x20, 3, 0x40, 6, 0x80, 12, 0, 25, 0x90, 0x65, 0x90, 0x65, 2, 0x80, 8, 3} {
		config[i+2] = ^x
	}
	return info, config
}

func TestA7ProReceiverAndCable(t *testing.T) {
	for _, pid := range []uint16{0x1021, 0x0010} {
		key := usbID{0x5253, pid}
		info, config := classicTestFrames()
		if pid == 0x0010 {
			info[10], info[12] = 0xff, 0xfe
		}
		calls := 0
		read := func(q []byte, match func([]byte) bool) ([]byte, error) {
			calls++
			if match(q) || match([]byte{0x11, 0xf9}) || match(bytes.Repeat([]byte{255}, 65)) {
				t.Fatal("接受了回显、短包或空数据")
			}
			if bytes.Equal(q, classicRequest(false)) && match(info) && !match(config) {
				return info, nil
			}
			if bytes.Equal(q, classicRequest(true)) && match(config) && !match(info) {
				return config, nil
			}
			t.Fatalf("未授权查询 %x", q)
			return nil, errFrame
		}
		d := readExtraMouse("A", key, extraMice[key], read, true)
		got := guiReadDevice(d)
		if got.Name != "迈从 A7 Pro" || got.Vendor != "mchose" || got.Status != "online" || got.Battery.Percent == nil || *got.Battery.Percent != 71 || got.DPI.X == nil || *got.DPI.X != 1600 || got.Rate.Hz == nil || *got.Rate.Hz != 1000 {
			t.Fatalf("%+v", got)
		}
		if got.Battery.Charging == nil || *got.Battery.Charging != (pid == 0x10) || !got.Capabilities.DPIReadOnly || !got.Capabilities.RateReadOnly {
			t.Fatal(got)
		}
		if pid == 0x1021 && (calls != 4 || !strings.Contains(got.ID, "#model=5253:0010")) {
			t.Fatal("没有复核接收器身份")
		}
		if _, changed, e := setMouseDPI(d, dpiValue{800, 800}); e == nil || changed {
			t.Fatal("只读驱动接受了 DPI 设置")
		}
		if _, changed, e := setMouseRate(d, 500); e == nil || changed {
			t.Fatal("只读驱动接受了回报率设置")
		}
	}
}

func TestClassicStaleConfigurationAndPairing(t *testing.T) {
	key := usbID{0x3837, 0x100b}
	for _, mode := range []string{"ok", "badConfig", "asleep", "switched", "invalidBattery", "noConfig"} {
		info, config := classicTestFrames()
		v2 := append([]byte(nil), info...)
		copy(v2, []byte{0x11, 0xf9, 0xc8, 0xc7, 0xe7, 0xbf, 0xfa, 0xd5, 0xfd, 0xfb, 0xf6, 0xaa, 0xff, 0xa8})
		config[4] = ^byte(0x51)
		reads := 0
		read := func(q []byte, _ func([]byte) bool) ([]byte, error) {
			reads++
			if mode == "asleep" {
				return q, nil
			}
			if q[0] == 0x11 {
				if mode == "switched" && reads > 1 {
					return info, nil
				}
				if mode == "invalidBattery" {
					v2[11] = 0
				}
				return v2, nil
			}
			if mode == "badConfig" && reads == 3 {
				config[4] = 0xff
			}
			if mode == "noConfig" {
				return nil, errors.New("不应查询")
			}
			return config, nil
		}
		got := guiReadDevice(readExtraMouse("rx", key, extraMice[key], read, mode != "noConfig"))
		switch mode {
		case "asleep", "switched", "invalidBattery":
			if got.Status == "online" || got.Battery.Percent != nil || got.DPI.X != nil {
				t.Fatalf("%s %+v", mode, got)
			}
		case "badConfig", "noConfig":
			if got.Status != "online" || got.DPI.X != nil || got.Rate.Hz != nil || (mode == "noConfig" && reads > 1) {
				t.Fatalf("%s %+v", mode, got)
			}
		default:
			if got.Name != "迈从 A7 V2 Pro" || got.Rate.Hz == nil || *got.Rate.Hz != 8000 || *got.Battery.Percent != 85 {
				t.Fatal(got)
			}
		}
	}
}

func TestExtraBatteryFrames(t *testing.T) {
	for _, tc := range []struct {
		key    usbID
		vendor string
		prefix []byte
		level  int
	}{
		{usbID{0x2023, 0xf013}, "mchose", []byte{0, 0xa1, 0, 0, 0, 0, 0x83, 1, 73}, 8},
		{usbID{0x3837, 0x4245}, "mchose", []byte{0, 0xaa, 0x30, 0, 0, 0, 0, 0, 0, 73, 0}, 9},
		{usbID{0x391d, 0x1a03}, "vgn", []byte{0, 0x55, 0x30, 0, 0, 0, 0, 0, 0, 73, 0}, 9},
		{usbID{0x391d, 0x1a18}, "vgn", []byte{0xa0, 2, 0x25, 73}, 3},
		{usbID{0x391d, 0x1a22}, "vgn", []byte{0xb4, 6}, 20},
		{usbID{0x372e, 0x10ad}, "vgn", []byte{0x20, 0x11, 0, 0, 0, 0, 0, 0, 8}, 17},
		{usbID{0x3554, 0xf503}, "vgn", []byte{8, 4}, 6},
		{usbID{0x25a7, 0xfa7c}, "vgn", []byte{9, 4}, 6},
		{usbID{0x3554, 0xf58a}, "vxe", []byte{8, 4}, 6},
		{usbID{0x373b, 0x1216}, "atk", []byte{8, 0x72, 2, 0, 1, 7, 0, 73}, 7},
	} {
		p := extraMice[tc.key]
		reader := func(q []byte, match func([]byte) bool) ([]byte, error) {
			if !validExtraQuery(p.protocol, q) || match(q) || match(q[:2]) {
				t.Fatal(tc.key)
			}
			r := make([]byte, len(q))
			copy(r, tc.prefix)
			r[tc.level] = 101
			if match(r) {
				t.Fatal("超出百分比")
			}
			r[tc.level] = 73
			if p.protocol == vgnKC2 {
				r[tc.level] |= 128
			}
			if p.protocol == compX || p.protocol == compXSplit {
				r[16] = 0x55 - sumBytes(r[:16]) + 1
				if match(r) {
					t.Fatal("校验错误")
				}
				r[16]--
			}
			if !match(r) {
				t.Fatalf("%x %x", tc.key, r)
			}
			return r, nil
		}
		d := guiReadDevice(readExtraMouse("usb", tc.key, p, reader, false))
		if d.Vendor != tc.vendor || d.Battery.Percent == nil || *d.Battery.Percent != 73 || d.DPI.X != nil || d.Rate.Hz != nil || !d.Capabilities.DPIReadOnly {
			t.Fatalf("%+v", d)
		}
	}
}

func TestExtraV3InfoAndReadOnlyRazer(t *testing.T) {
	p := make([]byte, 14)
	copy(p, []byte{0x37, 0x38, 0x3a, 0x40})
	p[11], p[12] = 1, 82
	rx := usbID{0x3837, 0x101d}
	reply := mchoseFixture(0x0900, p)
	if b, e := parseExtraBattery(mchoseV3Info, rx, reply); e != nil || b.Percent != 82 || !b.Charging {
		t.Fatal(b, e)
	}
	if _, e := parseExtraBattery(mchoseV3Info, usbID{0x3837, 0x403b}, reply); e == nil {
		t.Fatal("有线型号不匹配")
	}
	p[2], p[3] = 0x1d, 0x10
	if _, e := parseExtraBattery(mchoseV3Info, rx, mchoseFixture(0x0900, p)); e == nil {
		t.Fatal("不可把接收器 ID 当作鼠标响应")
	}
	for _, pid := range []uint16{0xe7, 0xe8, 0xea, 0xeb} {
		d := device{PID: pid, Info: models[pid]}
		c := deviceFeatures(d)
		if !c.Battery || !c.DPIReadOnly || len(c.DPIRanges) != 1 {
			t.Fatal(c)
		}
		if _, changed, e := setMouseDPI(d, dpiValue{800, 800}); changed || e == nil || e.Error() != c.DPIReason {
			t.Fatal("只读限制未生效", e)
		}
	}
}

func TestVGNF2MasterPlusReadOnly(t *testing.T) {
	key := usbID{0x3554, 0xfb56}
	reader := func(q []byte, match func([]byte) bool) ([]byte, error) {
		if !validExtraQuery(compXF2, q) {
			t.Fatal(q)
		}
		r := append([]byte(nil), q...)
		switch {
		case q[1] == 4:
			if q[16] != 0x49 {
				t.Fatal("错误校验")
			}
			copy(r[6:], []byte{61, 1, 0x0f, 0xa0})
		case q[1] == 8 && q[4] == 0:
			copy(r[6:], []byte{64, 21, 3, 82, 1, 84})
		case q[1] == 8 && q[4] == 16:
			copy(r[6:], []byte{31, 31, 0, 23})
		default:
			t.Fatalf("意外请求 %x", q)
		}
		r[16] = 0x55 - sumBytes(r[:16])
		if !match(r) || match(q) {
			t.Fatalf("%x", r)
		}
		return r, nil
	}
	d := guiReadDevice(readExtraMouse("rx", key, extraMice[key], reader, false))
	if d.DPI.X == nil || *d.DPI.X != 1600 || d.Rate.Hz == nil || *d.Rate.Hz != 8000 || d.Battery.VoltageMV == nil || *d.Battery.VoltageMV != 4000 {
		t.Fatal(d)
	}
	for _, q := range [][]byte{{8, 7}, {8, 8, 0, 0, 0x7f, 4}, {0, 0, 1}} {
		if validExtraQuery(compXF2, q) {
			t.Fatal("允许了非查询指令")
		}
	}
}
