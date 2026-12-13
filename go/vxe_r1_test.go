package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

// 实测的接收器回复样本，独立于生成请求的代码。
var r1WindowsBattery = []byte{8, 4, 0, 0, 0, 2, 0x5f, 0, 0x10, 0, 0, 0, 0, 0, 0, 0, 0xd8}

type r1Simulator struct {
	t                                                  *testing.T
	key                                                usbID
	online, mid, uid                                   byte
	system                                             [10]byte
	pair                                               [8]byte
	timeout, powerReads, configReads, closed           int
	noState, noModel, noPair, ignoreWrite, changeStage bool
	writes                                             [][]byte
}

func newR1Simulator(t *testing.T) *r1Simulator {
	return &r1Simulator{
		t: t, key: usbID{0x373b, 0x1085}, online: 1, mid: 32, uid: 0x93,
		system: [10]byte{1, 0x54, 4, 0x51, 1, 0x54, 0x10, 0x45, 1, 0x54},
		pair:   [8]byte{0x12, 0x12, 0, 0x31, 0x25, 0x25, 0, 0x0b},
	}
}
func (s *r1Simulator) probe() device {
	return probeR1("test-receiver", s.key, extraMice[s.key], s.read, s.write, func() error { s.closed++; return nil })
}
func (s *r1Simulator) read(q []byte, match func([]byte) bool) ([]byte, error) {
	s.t.Helper()
	if !validR1Read(s.key, q) || match(q) || s.closed != 0 {
		s.t.Fatalf("非法读取或接受回显 %x", q)
	}
	timeout := errors.New("模拟超时")
	var b []byte
	switch q[1] {
	case 3:
		if s.noState {
			return nil, timeout
		}
		b = r1Packet(3, 0, 1, []byte{s.online})
	case 4:
		s.powerReads++
		if s.powerReads <= s.timeout {
			return nil, timeout
		}
		b = bytes.Clone(r1WindowsBattery)
	case 0x10:
		if s.noModel {
			return nil, timeout
		}
		b = r1Packet(0x10, 0, 10, []byte{2, s.mid, 0, 0, 0, 0, s.uid, 0, 0, 0})
	case 8:
		s.configReads++
		switch q[4] {
		case 0:
			b = r1Packet(8, 0, 10, s.system[:])
		case 12, 20, 28, 36:
			if q[4] != 12+(s.system[4]/2)*8 {
				s.t.Fatalf("档位地址错误 %x", q)
			}
			if s.noPair {
				return nil, timeout
			}
			b = r1Packet(8, q[4], 8, s.pair[:])
			if s.changeStage {
				s.system[4], s.system[5] = 0, 0x55
			}
		}
	default:
		s.t.Fatalf("意外命令 %x", q)
	}
	if !match(b) {
		s.t.Fatalf("拒绝了有效回复 %x -> %x", q, b)
	}
	return b, nil
}
func (s *r1Simulator) write(q []byte) error {
	s.t.Helper()
	if !validR1Write(s.key, q) || s.closed != 0 {
		s.t.Fatalf("意外写入 %x", q)
	}
	s.writes = append(s.writes, bytes.Clone(q))
	if !s.ignoreWrite {
		if q[4] == 0 {
			copy(s.system[:], q[6:16])
		} else {
			copy(s.pair[:], q[6:14])
		}
	}
	return nil
}

func TestR1WindowsWakeAndSettings(t *testing.T) {
	s := newR1Simulator(t)
	s.timeout = 1
	d := s.probe()
	v := guiReadDevice(d)
	if v.Vendor != "vxe" || !strings.Contains(v.Name, "R1 SE+") || v.Status != "online" || v.Connection != "无线接收器" ||
		v.Battery.Percent == nil || *v.Battery.Percent != 95 || v.Battery.VoltageMV == nil || *v.Battery.VoltageMV != 4096 ||
		v.Battery.Charging == nil || *v.Battery.Charging || v.DPI.X == nil || *v.DPI.X != 1600 || v.Rate.Hz == nil || *v.Rate.Hz != 1000 ||
		v.Capabilities.DPIReadOnly || v.Capabilities.RateReadOnly || !v.Capabilities.SeparateAxes || len(v.Capabilities.DPIRanges) != 2 ||
		len(v.Capabilities.PollRates) != 4 || s.powerReads != 2 || len(s.writes) != 0 {
		t.Fatalf("唤醒后状态错误 %+v", v)
	}
	beforeSystem := s.system
	want := dpiValue{1600, 1200}
	if got, changed, err := setMouseDPI(d, want); err != nil || !changed || got != want {
		t.Fatalf("DPI %v %v %v", got, changed, err)
	}
	if s.pair != [8]byte{0x12, 0x12, 0, 0x31, 0x25, 0x1c, 0, 0x14} || s.system != beforeSystem || len(s.writes) != 1 || s.writes[0][4] != 12 {
		t.Fatalf("仅应修改当前的第 2 档 %x %x", s.pair, s.system)
	}
	beforePair := s.pair
	if got, changed, err := setMouseRate(d, 250); err != nil || !changed || got != 250 {
		t.Fatalf("回报率 %v %v %v", got, changed, err)
	}
	beforeSystem[0], beforeSystem[1] = 4, 0x51
	if s.pair != beforePair || s.system != beforeSystem || len(s.writes) != 2 || s.writes[1][4] != 0 {
		t.Fatalf("越界写入 %x", s.writes)
	}
	if _, changed, err := setMouseDPI(d, want); err != nil || changed {
		t.Fatal("同值重复写入")
	}
	if _, changed, err := setMouseRate(d, 250); err != nil || changed {
		t.Fatal("同值重复写入")
	}
	for _, bad := range []dpiValue{{201, 200}, {200, 199}, {10050, 800}, {18000, 18100}} {
		if _, _, err := setMouseDPI(d, bad); err == nil {
			t.Fatalf("允许非法值 %v", bad)
		}
	}
	if _, _, err := setMouseRate(d, 2000); err == nil {
		t.Fatal("允许超出 1K")
	}
	d.Backend.Close()
	d.Backend.Close()
	if _, _, err := setMouseRate(d, 500); err == nil || s.closed != 1 || len(s.writes) != 2 {
		t.Fatal("关闭后发送或重复发送")
	}
}

func TestR1SESharedReceiver(t *testing.T) {
	s := newR1Simulator(t)
	s.key, s.mid = usbID{0x3554, 0xf58e}, 29
	s.system[2], s.system[3], s.system[4], s.system[5] = 8, 0x4d, 6, 0x4f
	d := s.probe()
	if d.Info.Name != "VXE R1 SE" {
		t.Fatal(d.Info)
	}
	if _, ok, err := setMouseDPI(d, dpiValue{3200, 3200}); err != nil || !ok || len(s.writes) != 1 || s.writes[0][4] != 36 || s.pair != [8]byte{0x4b, 0x4b, 0, 0xbf, 0x25, 0x25, 0, 0x0b} {
		t.Fatalf("第七档写入 %v %x", err, s.writes)
	}
	s.uid++
	if s.probe().ID == d.ID {
		t.Fatal("重新配对同型号后标识未改变")
	}
}

func TestR1ProfileRestoreAndRePair(t *testing.T) {
	s := newR1Simulator(t)
	service := newGUIService(func() ([]device, error) {
		s.closed = 0
		return []device{s.probe()}, nil
	})
	defer service.Close()
	service.profileDir = t.TempDir()
	snap, err := service.Scan()
	if err != nil || len(snap.Devices) != 1 || s.closed != 1 {
		t.Fatalf("扫描失败或未关闭句柄 %v", err)
	}
	id := snap.Devices[0].ID
	first := valuesOf(snap.Devices[0])
	if _, err := service.SetDPI(id, 800, 1200); err != nil {
		t.Fatal(err)
	}
	if _, err := service.SetRate(id, 500); err != nil {
		t.Fatal(err)
	}
	result, err := service.restoreProfile(id, first)
	if err != nil || !result.Changed || valuesOf(result.Device) != first || len(s.writes) != 4 || s.closed != 1 {
		t.Fatalf("备份和恢复错误 %+v %v", result, err)
	}
	s.uid++
	if _, err := service.SetRate(id, 250); err == nil || len(s.writes) != 4 {
		t.Fatal("重新配对后不允许旧界面继续修改设备")
	}
}

func TestR1PowerVariants(t *testing.T) {
	for _, tc := range []struct {
		frame   []byte
		pct, mv int
		known   bool
	}{
		{[]byte{8, 4, 0, 0, 0, 2, 0x5a, 0, 0x0f, 0xc6, 0, 0, 0, 0, 0, 0, 0x18}, 90, 4038, true},
		{r1Packet(4, 0, 1, []byte{5}), 5, 0, false},
		{r1Packet(4, 0, 2, []byte{63, 0xff}), 63, 0, false},
		{r1Packet(4, 0, 0, []byte{44, 1, 0x0f, 0x00}), 44, 3840, true},
	} {
		r, err := r1Battery(func(q []byte, match func([]byte) bool) ([]byte, error) {
			if !match(tc.frame) {
				t.Fatalf("未识别电量回复 %x", tc.frame)
			}
			return tc.frame, nil
		})
		if err != nil || r.Percent != tc.pct || r.VoltageMV != tc.mv || r.ChargeKnown != tc.known {
			t.Fatalf("电量回复解析错误 %+v %v", r, err)
		}
	}
	_, err := r1Battery(func(q []byte, match func([]byte) bool) ([]byte, error) {
		b := bytes.Clone(r1WindowsBattery)
		b[16]++
		if match(b) {
			t.Fatal("不应接受校验和错误的电量")
		}
		return nil, errors.New("timeout")
	})
	if err == nil || !strings.Contains(err.Error(), "校验") {
		t.Fatal("未能区分校验错误和设备无响应")
	}
}

func TestR1PowerIndependentOfControls(t *testing.T) {
	for _, tc := range []struct {
		name             string
		init             func(*r1Simulator)
		power, dpi, rate bool
	}{
		{"电量超时", func(s *r1Simulator) { s.timeout = 2 }, false, true, true},
		{"无在线命令", func(s *r1Simulator) { s.noState = true }, true, true, true},
		{"缺少型号", func(s *r1Simulator) { s.noModel = true }, true, false, false},
		{"其他鼠标", func(s *r1Simulator) { s.mid = 12 }, true, false, false},
		{"系统字段损坏", func(s *r1Simulator) { s.system[3]++ }, true, false, false},
		{"未使用的配置字节损坏", func(s *r1Simulator) { s.system[9]++ }, true, true, false},
		{"DPI超时", func(s *r1Simulator) { s.noPair = true }, true, false, true},
		{"相邻档位损坏", func(s *r1Simulator) { s.pair[0]++ }, true, false, true},
		{"读取中切换档位", func(s *r1Simulator) { s.changeStage = true }, true, false, false},
		{"另一版接收器", func(s *r1Simulator) { s.key = usbID{0x373b, 0x10c9} }, true, false, false},
		{"有线", func(s *r1Simulator) { s.key = usbID{0x3554, 0xf58f} }, true, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newR1Simulator(t)
			tc.init(s)
			d := s.probe()
			v := guiReadDevice(d)
			if v.Status != "online" || (v.Battery.Percent != nil) != tc.power || v.Capabilities.DPIReadOnly == tc.dpi || v.Capabilities.RateReadOnly == tc.rate {
				t.Fatalf("能力错误 %+v", v)
			}
			if !tc.dpi {
				if _, _, err := setMouseDPI(d, dpiValue{800, 800}); err == nil {
					t.Fatal("不应允许修改 DPI")
				}
			}
			if !tc.rate {
				if _, _, err := setMouseRate(d, 125); err == nil {
					t.Fatal("不应允许修改回报率")
				}
			}
			if len(s.writes) != 0 {
				t.Fatal("意外发送写命令")
			}
		})
	}
}
func TestR1OfflineDoesNotShowCachedConfig(t *testing.T) {
	for _, unknown := range []bool{false, true} {
		s := newR1Simulator(t)
		s.online = 0
		s.noState = unknown
		if unknown {
			s.timeout = 2
		}
		d := s.probe()
		v := guiReadDevice(d)
		if d.Backend != nil || v.Status != "unavailable" || v.DPI.X != nil || v.Battery.Percent != nil || s.configReads != 0 || !strings.Contains(v.Battery.Error, "VXE") {
			t.Fatalf("休眠状态错误 %+v", v)
		}
	}
}
func TestR1WriteGuards(t *testing.T) {
	for _, change := range []func(*r1Simulator){
		func(s *r1Simulator) { s.uid++ },
		func(s *r1Simulator) { s.mid = 12 },
		func(s *r1Simulator) { s.online = 0 },
		func(s *r1Simulator) { s.changeStage = true },
		func(s *r1Simulator) { s.pair[0], s.pair[3] = 0x13, 0x30 },
	} {
		s := newR1Simulator(t)
		d := s.probe()
		change(s)
		if _, _, err := setMouseDPI(d, dpiValue{800, 800}); err == nil || len(s.writes) != 0 {
			t.Fatal("变化后仍发送")
		}
	}
	s := newR1Simulator(t)
	s.ignoreWrite = true
	d := s.probe()
	if got, _, err := setMouseRate(d, 500); err == nil || got != 1000 || len(s.writes) != 1 {
		t.Fatal("未确认读回就报告成功或重复写入")
	}
}

func TestR1Frames(t *testing.T) {
	s := newR1Simulator(t)
	q := r1Packet(4, 0, 0, nil)
	if !bytes.Equal(q, []byte{8, 4, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0x49}) || r1Response(q, r1WindowsBattery[1:]) == nil {
		t.Fatal("Windows 请求或短回复错误")
	}
	bad := bytes.Clone(r1WindowsBattery)
	bad[16]++
	for _, b := range [][]byte{q, bad, nil, q[:10], r1Packet(4, 0, 2, []byte{101, 0}), r1Packet(4, 0, 2, nil), r1Packet(0x17, 0, 2, []byte{10}), r1Packet(4, 1, 2, []byte{10})} {
		if r1Response(q, b) != nil {
			t.Fatalf("错误电量帧 %x", b)
		}
	}
	if r1Response(r1Packet(8, 12, 8, nil), r1Packet(8, 20, 8, s.pair[:])) != nil {
		t.Fatal("接受其他档位")
	}
	for _, cmd := range []byte{1, 5, 6, 7, 9, 13, 15, 0x17, 90, 91} {
		if validR1Read(s.key, r1Packet(cmd, 0, 0, nil)) {
			t.Fatalf("扫描发送了 %x", cmd)
		}
	}
	for _, key := range []usbID{{0x3554, 0xf502}, {0x373b, 0x10c9}, {0x3554, 0xf58f}, {0x373b, 0x1305}} {
		if validR1Write(key, r1Packet(7, 12, 8, s.pair[:])) || validR1Read(key, r1Packet(8, 12, 8, nil)) {
			t.Fatalf("不应访问配置 %v", key)
		}
	}
	for _, addr := range []byte{1, 4, 10, 16, 40, 44, 0x70, 0xa9} {
		if validR1Write(s.key, r1Packet(7, addr, 8, s.pair[:])) {
			t.Fatalf("越界写入 %x", addr)
		}
	}
}

func TestR1PAW3395SE(t *testing.T) {
	for dpi, code := range map[int]byte{200: 4, 300: 6, 350: 8, 800: 0x12, 1600: 0x25, 3200: 0x4b, 10000: 235} {
		b, ok := encodeR1DPI(dpiValue{dpi, dpi})
		if !ok || b[0] != code || b[1] != code || b[2] != 0 {
			t.Fatalf("%d -> %x", dpi, b)
		}
	}
	for x := 200; x <= 18000; x += 50 {
		d := dpiValue{x, 800}
		b, ok := encodeR1DPI(d)
		if x > 10000 && x%100 != 0 {
			if ok {
				t.Fatal(x)
			}
			continue
		}
		got, valid := decodeR1DPI(b[:])
		if !ok || !valid || got != d || x > 10000 && b[2] != 2 {
			t.Fatalf("%v -> %x -> %v", d, b, got)
		}
	}
	for _, b := range [][]byte{{7, 7, 0, 0x47}, {0x12, 0x12, 0, 0}, {0x12, 0x12, 1, 0x30}, {0, 0, 0, 0x55}, nil} {
		if _, ok := decodeR1DPI(b); ok {
			t.Fatalf("损坏的档位 %x", b)
		}
	}
}
