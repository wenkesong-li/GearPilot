package main

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestGPW5ReceiverLongReports(t *testing.T) {
	for _, onboard := range []bool{false, true} {
		sim := newLogiSimulator(true)
		sim.features[0x8100] = 25
		var rateList, rateRead bool
		tr := logiTransportFunc(func(q []byte, match func([]byte) bool, d time.Duration) ([]byte, error) {
			if q[0] != 0x11 || len(q) != 20 || q[1] != 1 {
				t.Fatalf("额外槽位、配对表或短报文 %x", q)
			}
			fn := q[3] & 0xf0
			if q[2] == 21 {
				if q[4] != 1 {
					t.Fatalf("无线回报率参数无效 %x", q)
				}
				if fn == 0x10 {
					rateList = true
				}
				if fn == 0x20 {
					rateRead = true
				}
			}
			if q[2] == 25 {
				r := make([]byte, 20)
				copy(r, q[:4])
				switch fn {
				case 0x20:
					r[4] = 2
					if onboard {
						r[4] = 1
					}
				case 0:
					copy(r[4:], []byte{1, 1, 0, 5, 1, 5, 6, 0, 255})
				case 0x40:
					r[5] = 2
				case 0x50:
					if q[4] != 0 || q[5] != 2 || q[6] != 0 || q[7] != 0 {
						t.Fatalf("不是当前配置 %x", q)
					}
					copy(r[4:], []byte{6, 0, 0, 0, 0xee, 0, 0x20, 0, 0, 0x40, 6, 0x40, 6})
				default:
					t.Fatalf("修改了板载配置 %x", q)
				}
				return r, nil
			}
			r, e := sim.Exchange(q, match, d)
			if e != nil {
				return r, e
			}
			switch q[2] {
			case 5:
				copy(r[11:], []byte{0x40, 0xbd, 0xc0, 0xa8, 0, 0})
			case 11:
				if fn == 0 {
					r[5] = 0
				} else {
					return []byte{0x10, 1, 11, q[3], 71, 0, 0}, nil
				}
			}
			return r, nil
		})
		g := &logitechHIDGroup{pid: 0xc54d, id: "receiver", connection: "LIGHTSPEED"}
		rx, _ := logitechReceiver(g.pid)
		ds := probeLogitechGroup(g, rx, true, tr)
		if len(ds) != 1 || ds[0].Backend == nil {
			t.Fatalf("未发现 GPW5 %+v", ds)
		}
		got := guiReadDevice(ds[0])
		if got.Status != "online" || !strings.Contains(got.Name, "GPW5") || got.Battery.Percent == nil || *got.Battery.Percent != 71 || !strings.Contains(got.ID, "#slot=1#id=unit:") {
			t.Fatalf("%+v", got)
		}
		dpi, hz := 800, 250
		if onboard {
			dpi, hz = 1600, 8000
		}
		if got.DPI.X == nil || *got.DPI.X != dpi || got.Rate.Hz == nil || *got.Rate.Hz != hz || !rateList || rateRead == onboard {
			t.Fatalf("板载=%v %+v", onboard, got)
		}
		if _, _, e := setMouseDPI(ds[0], dpiValue{1200, 1200}); e == nil {
			t.Fatal("不应写入 GPW5")
		}
		if _, _, e := setMouseRate(ds[0], 500); e == nil || sim.writes != 0 {
			t.Fatal("不应写入回报率")
		}
		closeDevices(ds)
	}
}

func TestGPWWiredAndSharedReceiver(t *testing.T) {
	for _, pid := range []uint16{0xc088, 0xc094, 0xc09b, 0xc09a, 0xc0a0, 0xc09f, 0xc0a8} {
		s := newLogiSimulator(true)
		tr := logiTransportFunc(func(q []byte, match func([]byte) bool, d time.Duration) ([]byte, error) {
			if q[1] != 1 || q[0] != 0x10 {
				return nil, errors.New("only short requests on index 1")
			}
			if q[2] == 21 && q[4] != 0 {
				t.Fatal("有线设备查询了无线档位")
			}
			return s.Exchange(q, match, d)
		})
		g := &logitechHIDGroup{pid: pid, id: "wired"}
		ds := probeLogitechGroup(g, receiverInfo{}, false, tr)
		if len(ds) != 1 || ds[0].Backend == nil || !strings.Contains(ds[0].Info.Name, "GPW") {
			t.Fatalf("%04x %+v", pid, ds)
		}
		closeDevices(ds)
	}
	m := logitechMouse{Name: "PRO X2 SUPERSTRIIKE"}
	if !strings.Contains(m.gamingName(0xc54d, 0), "GPW5") {
		t.Fatal("固件名称未匹配")
	}
	m.Name = "G502"
	if m.gamingName(0xc54d, 0) != "G502" {
		t.Fatal("共用接收器被错误命名")
	}
	if !logitechCollection(0xc54f, 0xff43, 0x301, false) || !logitechCollection(0xc0a9, 0xff43, 0x302, false) || logitechCollection(0xc54d, 0xff43, 0x302, false) {
		t.Fatal("直通设备集合错误")
	}
	keyboard := newLogiSimulator(true)
	keyboard.kind = 0
	g := &logitechHIDGroup{pid: 0xc54f, id: "keyboard"}
	rx, _ := logitechReceiver(g.pid)
	ds := probeLogitechGroup(g, rx, true, keyboard)
	if len(ds) != 1 || ds[0].Backend != nil || keyboard.writes != 0 {
		t.Fatal("把键盘当作鼠标")
	}
}
