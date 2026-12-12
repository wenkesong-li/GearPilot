package main

import (
	"bytes"
	"errors"
	"fmt"
	"time"
)

// 仅 F1 Pro 的两种连接。F1、F1 V2、F1 V5 和其他共用 CompX 电量包的设备不可复用写入。
func isF1Pro(key usbID) bool {
	return key.vid == 0x3554 && (key.pid == 0xf502 || key.pid == 0xf503)
}

// 参考 VGN-DragonflyF1ProMax-TrayMenu 的 F503 切档记录及 OpenMouse 的 PAW3395 编码。
// 每次以设备当前的档位表为准，不假设第一个档位就是 400 DPI。
type f1Profile struct {
	rate, count, active byte
	levels              [6]int
}
type f1ProMouse struct {
	*mouseSnapshot
	profile f1Profile
	read    reportReader
	write   func([]byte) error
	release func() error
}

func (d *f1ProMouse) ReadBattery() (reading, error) {
	if !d.capabilities.Battery {
		return reading{}, errors.New("此连接未返回有效电量")
	}
	return d.battery, nil
}

func (d *f1ProMouse) Close() error {
	if d.release == nil {
		return nil
	}
	release := d.release
	d.release = nil
	return release()
}

func f1ReadBlock(read reportReader, address, length byte) ([]byte, error) {
	q := make([]byte, 17)
	q[0], q[1], q[4], q[5] = 8, 8, address, length
	q[16] = 0x55 - sumBytes(q)
	if !validCompXRead(q) {
		return nil, errUnsupported
	}
	match := func(r []byte) bool {
		return len(r) == 17 && bytes.Equal(r[:6], q[:6]) && sumBytes(r) == 0x55 && !bytes.Equal(r, q)
	}
	b, err := read(q, match)
	if err != nil {
		return nil, err
	}
	if !match(b) {
		return nil, errFrame
	}
	return b[6 : 6+length], nil
}

func f1Encode(dpi int) []byte {
	if dpi < 100 || dpi > 26000 || dpi%50 != 0 {
		return nil
	}
	n := (dpi / 50) - 1
	low, flags := byte(n), byte(n>>8)*0x44
	return []byte{low, low, flags, 0x55 - low - low - flags}
}

func readF1Profile(read reportReader) (f1Profile, error) {
	var p f1Profile
	h, err := f1ReadBlock(read, 0, 6)
	if err != nil {
		return p, err
	}
	for i := 0; i < 6; i += 2 {
		if h[i]+h[i+1] != 0x55 {
			return p, errFrame
		}
	}
	p.rate, p.count, p.active = h[0], h[2], h[4]
	if p.count < 1 || int(p.count) > len(p.levels) || p.active >= p.count {
		return p, errFrame
	}
	for i := byte(0); i < p.count; i++ {
		b, err := f1ReadBlock(read, 12+4*i, 4)
		if err != nil {
			return p, err
		}
		v := 50 * (1 + int(b[0]) + int(b[2]>>2&3)*256)
		if !bytes.Equal(b, f1Encode(v)) {
			return p, errors.New("未识别的双轴 DPI 档位或校验值")
		}
		p.levels[i] = v
	}
	again, err := f1ReadBlock(read, 0, 6)
	if err != nil || !bytes.Equal(h, again) {
		return p, errors.New("读取期间鼠标档位发生变化")
	}
	return p, nil
}

func (p f1Profile) request(dpi int) ([]byte, f1Profile) {
	encoded := f1Encode(dpi)
	if len(encoded) == 0 || p.levels[p.active] == dpi {
		return nil, p
	}
	address := byte(12) + 4*p.active
	next := p
	next.levels[p.active] = dpi
	for i := byte(0); i < p.count; i++ {
		if p.levels[i] == dpi {
			address, encoded = 4, []byte{i, 0x55 - i}
			next = p
			next.active = i
			break
		}
	}
	q := make([]byte, 17)
	q[0], q[1], q[4], q[5] = 8, 7, address, byte(len(encoded))
	copy(q[6:], encoded)
	q[16] = 0x55 - sumBytes(q[:16])
	return q, next
}

func (d *f1ProMouse) SetDPI(want dpiValue) (dpiValue, bool, error) {
	if d.release == nil || d.write == nil || want.X != want.Y || f1Encode(want.X) == nil {
		return d.dpi, false, errors.New("蜻蜓 F1 Pro 仅支持双轴相同的 100–26000 DPI，步长 50")
	}
	before, err := readF1Profile(d.read)
	if err != nil || before != d.profile {
		return d.dpi, false, errors.New("蜻蜓 F1 Pro 配置已改变或读取失败，未写入，请刷新")
	}
	q, expected := before.request(want.X)
	if q == nil {
		return d.dpi, false, nil
	}
	if err = d.write(q); err != nil {
		return d.dpi, false, fmt.Errorf("DPI 发送结果未确认，未重试：%w", err)
	}
	// 固件可以不回复写命令。只回读，不重发，核对其他档位和回报率未变化。
	for i := 0; i < 3; i++ {
		time.Sleep(35 * time.Millisecond)
		after, e := readF1Profile(d.read)
		if e == nil && after == expected {
			d.profile, d.dpi = after, want
			d.capabilities.DPIStages = append([]int(nil), after.levels[:after.count]...)
			return want, true, nil
		}
		if e != nil || after != before {
			break
		}
	}
	return d.dpi, true, errors.New("蜻蜓 F1 Pro 未确认目标 DPI 或其他档位发生变化，请退出 VGN HUB 后刷新核对")
}

func newF1Mouse(s *mouseSnapshot, read reportReader, write func([]byte) error, release func() error) (*f1ProMouse, error) {
	p, err := readF1Profile(read)
	if err != nil {
		return nil, err
	}
	value := p.levels[p.active]
	s.dpi = dpiValue{value, value}
	s.capabilities.DPIStages = append([]int(nil), p.levels[:p.count]...)
	s.capabilities.DPIReadOnly = false
	s.capabilities.DPIReason = ""
	s.capabilities.DPIRanges = []dpiRange{{100, 26000, 50}}
	s.capabilities.Notes = []string{"蜻蜓 F1 Pro 实验性支持。已有 DPI 直接切档，其他数值会改写当前档位。请勿同时操作 VGN HUB 或重新配对接收器。"}
	s.capabilities.RateReadOnly = true
	s.capabilities.RateReason = "此接口暂不修改回报率"
	s.rate = map[byte]int{8: 125, 4: 250, 2: 500, 1: 1000, 16: 2000, 32: 4000}[p.rate]
	if s.rate != 0 {
		s.capabilities.PollRates = []int{s.rate}
	}
	return &f1ProMouse{mouseSnapshot: s, profile: p, read: read, write: write, release: release}, nil
}
