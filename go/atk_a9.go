package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"time"
)

const a9AirPlusName = "ATK A9 Air 大师版+"

func a9Compx(k usbID) bool {
	return k.vid == 0x373b && (k.pid == 0x1278 || k.pid == 0x1279 || k.pid == 0x127f || k.pid == 0x1293)
}

type a9Identity struct {
	cid byte
	mid byte
	uid [4]byte
}

func a9Model(k usbID, read reportReader) (a9Identity, error) {
	var id a9Identity
	b, err := r1Query(read, 0x10, 0, 0)
	if err != nil {
		return id, err
	}
	id.cid, id.mid = b[0], b[1]
	if !a9Compx(k) || b[0] != 1 {
		return id, fmt.Errorf("接收器回复的型号为 %d,%d", b[0], b[1])
	}
	// The shared receiver cannot distinguish the two mice that report 1,6.
	if !(b[1] == 40 && k.pid != 0x1293 || b[1] == 54 && k.pid != 0x127f) {
		return id, fmt.Errorf("接收器回复的型号为 %d,%d", b[0], b[1])
	}
	if len(b) == 10 {
		copy(id.uid[:], b[6:10])
	}
	return id, nil
}

var a9Rates = map[byte]int{8: 125, 4: 250, 2: 500, 1: 1000, 16: 2000, 32: 4000, 64: 8000}

func a9Packet(cmd byte, addr uint16, n byte, p []byte) []byte {
	q := r1Packet(cmd, byte(addr), n, p)
	q[3] = byte(addr >> 8)
	q[16] = 0x55 - sumBytes(q[:16])
	return q
}
func a9Allowed(q []byte, write bool) bool {
	if len(q) != 17 || q[0] != 8 || q[2] != 0 || sumBytes(q) != 0x55 {
		return false
	}
	addr := binary.BigEndian.Uint16(q[3:5])
	if !write {
		if !bytes.Equal(q[6:16], make([]byte, 10)) {
			return false
		}
		if q[1] == 4 || q[1] == 0x10 {
			return addr == 0 && q[5] == 0
		}
		if q[1] != 8 {
			return false
		}
	} else if q[1] != 7 {
		return false
	}
	if addr == 0 {
		if !write {
			return q[5] == 6
		}
		return q[5] == 2 && a9Rates[q[6]] > 0 && q[6]+q[7] == 0x55 && bytes.Equal(q[8:16], make([]byte, 8))
	}
	if addr < 0x1b00 || addr > 0x1b1e || (addr-0x1b00)%6 != 0 || q[5] != 6 {
		return false
	}
	if write {
		_, ok := a9Decode(q[6:12])
		return ok && q[10] == 0 && bytes.Equal(q[12:16], make([]byte, 4))
	}
	return true
}
func a9Axis(v int) bool { return v >= 50 && v <= 40000 && v%10 == 0 }
func a9Decode(p []byte) (dpiValue, bool) {
	if len(p) != 6 || sumBytes(p) != 0x55 || p[4]&^0x11 != 0 {
		return dpiValue{}, false
	}
	x, y := int(binary.LittleEndian.Uint16(p))+1, int(binary.LittleEndian.Uint16(p[2:]))+1
	if p[4]&1 != 0 {
		x *= 2
	}
	if p[4]&16 != 0 {
		y *= 2
	}
	return dpiValue{x, y}, a9Axis(x) && a9Axis(y)
}
func a9Block(read reportReader, addr uint16) ([6]byte, error) {
	var out [6]byte
	q := a9Packet(8, addr, 6, nil)
	match := func(b []byte) bool {
		return len(b) == 17 && bytes.Equal(b[:6], q[:6]) && !bytes.Equal(b, q) && sumBytes(b) == 0x55
	}
	b, err := read(q, match)
	if err != nil {
		return out, err
	}
	if !match(b) {
		return out, errFrame
	}
	copy(out[:], b[6:12])
	return out, nil
}

type a9Config struct{ sys, stage [6]byte }

func (c a9Config) addr() uint16 { return 0x1b00 + 6*uint16(c.sys[4]) }
func a9ConfigRead(read reportReader) (a9Config, error) {
	var c a9Config
	sys, err := a9Block(read, 0)
	if err != nil {
		return c, err
	}
	if sys[0]+sys[1] != 0x55 || sys[2]+sys[3] != 0x55 || sys[4]+sys[5] != 0x55 || sys[2] < 1 || sys[2] > 6 || sys[4] >= sys[2] {
		return c, errFrame
	}
	c.sys = sys
	c.stage, _ = a9Block(read, c.addr())
	again, err := a9Block(read, 0)
	if err != nil || again != sys {
		return a9Config{}, errors.New("ATK 配置发生变化，请刷新")
	}
	return c, nil
}

type a9Mouse struct {
	mouseSnapshot
	key         usbID
	identity    a9Identity
	config      a9Config
	read        reportReader
	write       func([]byte) error
	closeHandle func() error
}

func (m *a9Mouse) Close() error {
	if m.closeHandle == nil {
		return nil
	}
	f := m.closeHandle
	m.closeHandle = nil
	return f()
}
func probeA9(id string, k usbID, p usbMouseProfile, read reportReader, write func([]byte) error, release func() error) device {
	bat, err := r1Battery(read)
	if err != nil {
		bat, err = r1Battery(read)
	}
	if err != nil {
		return extraIdentification(id, k, p, "ATK 电量读取失败，请唤醒鼠标并退出 ATK HUB 后刷新。"+err.Error(), true)
	}
	m := &a9Mouse{key: k, read: read, write: write, closeHandle: release}
	m.battery = bat
	reason := "已读到电量，接收器尚未确认 A9 Air 大师版+ 的型号。"
	m.capabilities = mouseFeatures{Battery: true, DPIReadOnly: true, RateReadOnly: true, DPIReason: reason, RateReason: reason}
	if ident, e := a9Model(k, read); e == nil {
		p.name = a9AirPlusName
		m.identity = ident
		id += fmt.Sprintf("#model=01:%02x", ident.mid)
		if ident.uid != [4]byte{} {
			digest := sha256.Sum256(append([]byte(id), ident.uid[:]...))
			id += fmt.Sprintf("-%x", digest[:8])
		}
		f := &m.capabilities
		f.DPIReason, f.RateReason = "当前 DPI 档位校验失败", "当前回报率配置校验失败"
		if c, e := a9ConfigRead(read); e == nil {
			m.config = c
			if m.rate = a9Rates[c.sys[0]]; m.rate != 0 {
				f.RateReadOnly, f.RateReason = false, ""
				f.PollRates = []int{125, 250, 500, 1000, 2000, 4000, 8000}
			}
			if v, ok := a9Decode(c.stage[:]); ok {
				m.dpi = v
				f.DPIRanges = []dpiRange{{50, 40000, 10}}
				f.SeparateAxes, f.DPIReadOnly, f.DPIReason = true, false, ""
				f.Notes = []string{"实验性设置。DPI 写入当前板载档位，应用后读回确认。"}
			}
		}
	} else {
		m.capabilities.Notes = []string{reason + " " + e.Error()}
		if k == (usbID{0x373b, 0x1278}) && ident.cid == 1 {
			name := ""
			switch ident.mid {
			case 31, 52:
				name = "ATK A9 Mini +"
			case 62, 63, 64:
				name = "ATK F1 V3 Ultimate +"
			}
			if name != "" {
				p.name = name
				id += fmt.Sprintf("#model=%02x:%02x", ident.cid, ident.mid)
				m.capabilities.DPIReason, m.capabilities.RateReason = snapshotReason, snapshotReason
				m.capabilities.Notes = []string{"已通过接收器读取鼠标型号和电量。"}
			}
		}
	}
	d := extraIdentification(id, k, p, "", false)
	d.Info.Kind, d.Info.Battery, d.Caps, d.Backend = "鼠标", true, nil, m
	return d
}
func (m *a9Mouse) verify(expected a9Config) error {
	if m.closeHandle == nil || m.write == nil {
		return errUnsupported
	}
	if _, err := r1Battery(m.read); err != nil {
		return errors.New("无法确认 ATK 鼠标在线，请刷新")
	}
	ident, err := a9Model(m.key, m.read)
	if err != nil || ident != m.identity {
		return errors.New("ATK 鼠标身份变化，请刷新")
	}
	c, err := a9ConfigRead(m.read)
	if err != nil || c != expected {
		return errors.New("ATK 配置未能核对，请刷新")
	}
	return nil
}
func (m *a9Mouse) apply(next a9Config, q []byte) (bool, error) {
	if !a9Allowed(q, true) {
		return false, errUnsupported
	}
	if err := m.verify(m.config); err != nil {
		return false, err
	}
	if next == m.config {
		return false, nil
	}
	if err := m.write(q); err != nil {
		return false, fmt.Errorf("ATK 设置发送结果未确认，请刷新：%w", err)
	}
	time.Sleep(120 * time.Millisecond)
	if err := m.verify(next); err != nil {
		return true, err
	}
	m.config = next
	return true, nil
}
func (m *a9Mouse) SetDPI(v dpiValue) (dpiValue, bool, error) {
	if m.capabilities.DPIReadOnly {
		return m.dpi, false, errors.New(m.capabilities.DPIReason)
	}
	if !a9Axis(v.X) || !a9Axis(v.Y) {
		return m.dpi, false, errors.New("两轴分别支持 50 至 40000 DPI，步长 10")
	}
	next := m.config
	if v != m.dpi {
		binary.LittleEndian.PutUint16(next.stage[:], uint16(v.X-1))
		binary.LittleEndian.PutUint16(next.stage[2:], uint16(v.Y-1))
		next.stage[4] = 0
		next.stage[5] = 0x55 - sumBytes(next.stage[:5])
	} else {
		return m.dpi, false, m.verify(next)
	}
	changed, err := m.apply(next, a9Packet(7, next.addr(), 6, next.stage[:]))
	if err == nil {
		m.dpi = v
	}
	return m.dpi, changed, err
}
func (m *a9Mouse) SetRate(hz int) (int, bool, error) {
	if m.capabilities.RateReadOnly {
		return m.rate, false, errors.New(m.capabilities.RateReason)
	}
	for code, rate := range a9Rates {
		if rate != hz {
			continue
		}
		next := m.config
		next.sys[0], next.sys[1] = code, 0x55-code
		changed, err := m.apply(next, a9Packet(7, 0, 2, next.sys[:2]))
		if err == nil {
			m.rate = hz
		}
		return m.rate, changed, err
	}
	return m.rate, false, errors.New("不支持此回报率")
}
