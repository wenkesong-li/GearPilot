package main

import (
	"bytes"
	"encoding/binary"
	"errors"
)

// A7 Pro 等早期设备通过 Feature Report 通信。仅命令及数据取反，报告 ID 保持原值。
func classicRequest(config bool) []byte {
	id, cmd, size := byte(0x11), byte(6), 21
	if config {
		id, cmd, size = 0x12, 0x67, 65
	}
	q := bytes.Repeat([]byte{0xff}, size)
	q[0], q[1] = id, ^cmd
	return q
}

func classicPayload(q, b []byte) ([]byte, error) {
	if len(b) != len(q) || b[0] != q[0] {
		return nil, errFrame
	}
	p := append([]byte(nil), b[2:]...)
	switch b[1] {
	case q[1]:
		for i := range p {
			p[i] = ^p[i]
		}
	case ^q[1]:
	default:
		return nil, errFrame
	}
	if bytes.Equal(p, make([]byte, len(p))) || bytes.Equal(p, bytes.Repeat([]byte{255}, len(p))) {
		return nil, errAsleep
	}
	return p, nil
}

func readClassicReport(read reportReader, config bool) ([]byte, error) {
	q := classicRequest(config)
	b, e := read(q, func(reply []byte) bool { _, err := classicPayload(q, reply); return err == nil })
	if e != nil {
		return nil, e
	}
	return classicPayload(q, b)
}

func classicIdentity(p []byte, key usbID, receiver bool) (usbID, reading, error) {
	if len(p) != 19 {
		return usbID{}, reading{}, errFrame
	}
	id := usbID{binary.LittleEndian.Uint16(p), binary.LittleEndian.Uint16(p[2:])}
	if id.pid == 0 || id.pid == 0xffff || (id.vid != 0x5253 && id.vid != 0x3837 && id.vid != 0x41e4 && id.vid != 1) {
		return usbID{}, reading{}, errFrame
	}
	if !receiver && id != key {
		alias := key.vid == 0x5253 && id.vid == key.vid && (key.pid == 0x1011 || key.pid == 0x11) && (id.pid == 0x1011 || id.pid == 0x11)
		realtek := key == (usbID{0x0bda, 0x4762}) && id == (usbID{1, 0x4762})
		if !alias && !realtek {
			return usbID{}, reading{}, errors.New("迈从直连设备型号与响应不符")
		}
	}
	if p[9] == 0 && (bytes.Equal(p[4:9], make([]byte, 5)) || bytes.Equal(p[4:9], bytes.Repeat([]byte{255}, 5))) {
		return usbID{}, reading{}, errAsleep
	}
	r, err := batteryValue(p[9], p[10])
	if p[10] == 2 {
		r.ChargeKnown, r.ChargeText = true, "已充满"
	}
	return id, r, err
}

func (s *mouseSnapshot) readClassic(key usbID, receiver bool, read reportReader, longFeature bool) (usbID, error) {
	identify := func() (usbID, reading, error) {
		p, e := readClassicReport(read, false)
		if e != nil {
			return usbID{}, reading{}, e
		}
		return classicIdentity(p, key, receiver)
	}
	id, r, e := identify()
	if e != nil {
		return usbID{}, e
	}
	s.battery = r
	m, known := classicModels[id]
	if !known || !longFeature {
		return id, nil
	}
	// 接收器的 Feature 缓冲区可能保留上次命令的答复，连续两次配置须一致。
	a, e := readClassicReport(read, true)
	if e == nil {
		var b []byte
		b, e = readClassicReport(read, true)
		if e == nil && !bytes.Equal(a, b) {
			e = errors.New("配置在读取期间发生变化，请刷新")
		}
	}
	if e == nil && receiver {
		current, battery, err := identify()
		if err != nil || current != id {
			return usbID{}, errors.New("接收器上的鼠标已切换或离线")
		}
		s.battery = battery
	}
	if e == nil {
		e = s.classicConfig(a, m.name, m.maxDPI, receiver)
	}
	s.configResult(e)
	return id, nil
}

func (s *mouseSnapshot) classicConfig(p []byte, model string, maxDPI int, receiver bool) error {
	if len(p) != 63 || p[0] > 2 || p[16] < 1 || p[16] > 6 {
		return errFrame
	}
	link := p[1]
	// 初代 A7 Pro 的无线档位也在第一个字节，V2 的无线档位在第二个字节。
	if receiver && model != "A7 Pro" {
		link = p[2]
	}
	stage, rate := int(link&15), int(link>>4)
	rates := []int{125, 500, 1000, 2000, 4000, 8000}
	if stage >= int(p[16]) || rate >= len(rates) {
		return errFrame
	}
	x := int(binary.LittleEndian.Uint16(p[4+stage*2:]))
	y := x
	if model == "L7 Ultra" {
		y = int(binary.LittleEndian.Uint16(p[51+stage*2:]))
	}
	if x < 1 || x > maxDPI || y < 1 || y > maxDPI {
		return errFrame
	}
	s.dpi, s.rate = dpiValue{x, y}, rates[rate]
	s.capabilities.DPIRanges = []dpiRange{{1, maxDPI, 1}}
	s.capabilities.SeparateAxes = model == "L7 Ultra"
	s.capabilities.PollRates = rates
	return nil
}
