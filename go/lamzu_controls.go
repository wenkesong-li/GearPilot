package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
	"time"
)

// 表内 stage 使用从 0 开始的索引。Aurora 需要整表写回，CompX 仅更新当前档的四字节。
type lamzuConfig struct {
	profile, count, stage, rate byte
	separateAxes                bool
	dpi                         [8]dpiValue
}

type lamzuMouse struct {
	mouseSnapshot
	key     usbID
	config  lamzuConfig
	read    reportReader
	write   func([]byte) error
	release func() error
}

func (m *lamzuMouse) Close() error {
	if m.release == nil {
		return nil
	}
	closeHandle := m.release
	m.release, m.write = nil, nil
	return closeHandle()
}

// Aurora env-models.json 的有线、1K 和 8K 接收器参数。
// 002E、0036 等共享接收器采用所配型号的共同范围。
func lamzuLimits(k usbID) (int, []int) {
	low := []int{125, 250, 500, 1000}
	high := []int{500, 1000, 2000, 4000, 8000}
	if k.vid == 0x3554 && k.pid == 0xf510 {
		return 26000, append(low, 2000, 4000)
	}
	model := lamzuMice[k]
	if model.protocol != lamzuAurora {
		return 26000, low
	}
	if k.vid == 0x373e {
		if k.pid == 0x001c || k.pid == 0x001d {
			return 30000, low
		}
		return 30000, high
	}
	switch k.pid {
	case 0x0003, 0x000b, 0x000d, 0x000f, 0x0013, 0x0019, 0x002b:
		return 30000, low
	case 0x0030, 0x0032, 0x0040, 0x0042, 0x0044, 0x0046, 0x0048, 0x0050, 0x0052, 0x0054, 0x0056, 0x0058, 0x005a:
		return 50000, high
	case 0x003f:
		return 30000, []int{125, 500, 1000, 2000, 4000, 8000}
	}
	if !model.receiver && k.pid < 0x002c {
		return 30000, low
	}
	return 30000, high
}

func lamzuRateCode(k usbID, hz int) byte {
	switch hz {
	case 125, 250, 500, 1000:
		return byte(1000 / hz)
	case 2000, 4000, 8000:
		if k.vid == 0x3554 {
			return byte(hz / 125)
		}
		return byte(hz / 125 * 2)
	}
	return 0
}

func lamzuRate(k usbID, code byte) int {
	_, rates := lamzuLimits(k)
	for _, hz := range rates {
		if lamzuRateCode(k, hz) == code {
			return hz
		}
	}
	// 有线版可以保留上次无线的高回报率字段，USB 有线上限为 1K。
	if k.vid == 0x3554 && k.pid == 0xf50f && (code == 0x10 || code == 0x20) {
		return 1000
	}
	if lamzuMice[k].protocol == lamzuAurora && code == 0x10 {
		return 1000
	}
	return 0
}

func (m *lamzuMouse) readConfig() (lamzuConfig, error) {
	if lamzuMice[m.key].protocol != lamzuAurora {
		return readLamzuCompX(m.read, lamzuMice[m.key].protocol)
	}
	var c lamzuConfig
	a, err := lamzuRead(m.read, 0x85, 0)
	if err != nil || a[0] < 1 || a[0] > 5 {
		return c, errFrame
	}
	c.profile = a[0]
	if r, e := lamzuRead(m.read, 0x80, c.profile); e == nil {
		c.rate = r[1]
	}
	if m.key.vid != 0x37b0 || (m.key.pid != 0x003e && m.key.pid != 0x003f) {
		axes, e := lamzuRead(m.read, 0x8d, c.profile)
		c.separateAxes = e == nil && axes[1] == 1
	}
	table, e := lamzuRead(m.read, 0x81, c.profile)
	if e != nil {
		return c, e
	}
	stage, e := lamzuRead(m.read, 0x82, c.profile)
	if e != nil || stage[1] < 1 || stage[1] > table[1] {
		return c, errFrame
	}
	c.stage, c.count = stage[1]-1, table[1]
	for i := 0; i < int(c.count); i++ {
		b := table[2+i*4:]
		c.dpi[i] = dpiValue{int(binary.BigEndian.Uint16(b)), int(binary.BigEndian.Uint16(b[2:]))}
	}
	return c, nil
}

func newLamzuMouse(k usbID, s mouseSnapshot, read reportReader) *lamzuMouse {
	m := &lamzuMouse{mouseSnapshot: s, key: k, read: read}
	c, err := m.readConfig()
	m.config = c
	m.rate = lamzuRate(k, c.rate)
	if m.rate != 0 {
		m.capabilities.PollRates = []int{m.rate}
		m.capabilities.RateReason = snapshotReason
	}
	if err == nil {
		v := c.dpi[c.stage]
		if v.X > 0 && v.Y > 0 && v.X <= 50000 && v.Y <= 50000 {
			m.dpi = v
			m.capabilities.DPIReason = snapshotReason
			m.capabilities.SeparateAxes = v.X != v.Y
			m.capabilities.DPIRanges = []dpiRange{{v.X, v.X, 1}}
			if v.X != v.Y {
				m.capabilities.DPIRanges = append(m.capabilities.DPIRanges, dpiRange{v.Y, v.Y, 1})
			}
		}
	}
	return m
}

func validLamzuDPI(v dpiValue, limit int) bool {
	return v.X >= 50 && v.X <= limit && v.X%50 == 0 && v.Y >= 50 && v.Y <= limit && v.Y%50 == 0
}

func (m *lamzuMouse) enableControls(write func([]byte) error, release func() error) bool {
	if m.config.count == 0 || m.rate == 0 || m.dpi.X == 0 {
		return false
	}
	maxDPI, rates := lamzuLimits(m.key)
	aurora := lamzuMice[m.key].protocol == lamzuAurora
	if aurora {
		for _, v := range m.config.dpi[:m.config.count] {
			if !validLamzuDPI(v, maxDPI) {
				return false
			}
		}
	}
	f := &m.capabilities
	f.PollRates, f.RateReadOnly, f.RateReason = rates, false, ""
	f.Notes = []string{"LAMZU 实验性设置。写入后将读取当前配置进行核对。"}
	if validLamzuDPI(m.dpi, maxDPI) && (m.config.separateAxes || m.dpi.X == m.dpi.Y) {
		f.DPIRanges = []dpiRange{{50, maxDPI, 50}}
		f.DPIReadOnly, f.DPIReason = false, ""
		f.SeparateAxes = m.config.separateAxes
		f.Notes = append(f.Notes, fmt.Sprintf("仅修改当前 DPI 档位（第 %d 档）。", m.config.stage+1))
	}
	m.write, m.release = write, release
	return true
}

func (m *lamzuMouse) SetDPI(want dpiValue) (dpiValue, bool, error) {
	limit, _ := lamzuLimits(m.key)
	if m.capabilities.DPIReadOnly || m.write == nil {
		return m.dpi, false, errUnsupported
	}
	if !validLamzuDPI(want, limit) || (!m.capabilities.SeparateAxes && want.X != want.Y) {
		return m.dpi, false, fmt.Errorf("LAMZU 支持 50–%d DPI，步长 50，请核对双轴设置", limit)
	}
	next := m.config
	next.dpi[next.stage] = want
	changed, err := m.apply(next, true)
	return m.dpi, changed, err
}

func (m *lamzuMouse) SetRate(hz int) (int, bool, error) {
	if m.capabilities.RateReadOnly || m.write == nil || !slices.Contains(m.capabilities.PollRates, hz) {
		return m.rate, false, errUnsupported
	}
	next := m.config
	if hz != m.rate {
		next.rate = lamzuRateCode(m.key, hz)
	}
	changed, err := m.apply(next, false)
	return m.rate, changed, err
}

func (m *lamzuMouse) apply(next lamzuConfig, dpi bool) (bool, error) {
	p := lamzuMice[m.key]
	if p.receiver {
		b, err := lamzuBattery(m.read, p.protocol, m.key)
		if err != nil || b.Percent == 0 {
			return false, errors.New("请唤醒鼠标后刷新，未写入")
		}
	}
	current, err := m.readConfig()
	if err != nil || current != m.config {
		return false, errors.New("LAMZU 配置已改变或无法核对，未写入，请刷新")
	}
	if current == next {
		return false, nil
	}
	q := lamzuWritePacket(p.protocol, next, dpi)
	if err = m.write(q); err != nil {
		return false, fmt.Errorf("LAMZU 发送结果未确认，未重试：%w", err)
	}
	for _, wait := range []time.Duration{90, 150, 250} {
		time.Sleep(wait * time.Millisecond)
		after, e := m.readConfig()
		if e != nil {
			continue
		}
		if after == next {
			m.config, m.dpi, m.rate = after, after.dpi[after.stage], lamzuRate(m.key, after.rate)
			return true, nil
		}
		if after != current {
			break
		}
	}
	return true, errors.New("LAMZU 写入后未能核对配置，请等待设备重新连接并刷新，勿重复写入")
}

func lamzuWritePacket(protocol mouseProtocol, c lamzuConfig, dpi bool) []byte {
	if protocol == lamzuAurora {
		q := make([]byte, 65)
		q[3], q[4], q[5], q[7], q[8] = 2, 2, 1, c.profile, c.rate
		if dpi {
			q[4], q[6], q[8] = 2+4*c.count, 1, c.count
			for i, v := range c.dpi[:c.count] {
				binary.BigEndian.PutUint16(q[9+i*4:], uint16(v.X))
				binary.BigEndian.PutUint16(q[11+i*4:], uint16(v.Y))
			}
		}
		return q
	}
	if !dpi {
		return r1Packet(7, 0, 2, []byte{c.rate, 0x55 - c.rate})
	}
	n := c.dpi[c.stage].X/50 - 1
	field := []byte{byte(n), byte(n), byte(n>>8) * 0x44, 0}
	field[3] = 0x55 - sumBytes(field)
	return r1Packet(7, 12+4*c.stage, 4, field)
}

// 旧版只查询当前配置、档位头和当前 DPI 行。地址和长度必须同时匹配。
func lamzuCompXQuery(q []byte) bool {
	return len(q) == 17 && bytes.Equal(q, r1Packet(q[1], q[4], q[5], nil)) &&
		((q[1] == 0x0e && q[4] == 0 && q[5] == 0) || (q[1] == 8 && ((q[4] == 0 && q[5] == 6) ||
			(q[4] >= 12 && q[4] <= 40 && q[4]%4 == 0 && q[5] == 4))))
}

func readLamzuCompX(read reportReader, protocol mouseProtocol) (lamzuConfig, error) {
	var c lamzuConfig
	field := func(cmd, addr, n byte) ([]byte, error) {
		size := n
		if cmd == 0x0e {
			size = 0
		}
		q := r1Packet(cmd, addr, size, nil)
		match := func(b []byte) bool {
			return len(b) == 17 && b[0] == mouseReports[protocol].input && b[1] == cmd && b[2] == 0 && b[3] == 0 && b[4] == addr && b[5] == n && sumBytes(b) == 0x55 && !bytes.Equal(q, b)
		}
		b, err := read(q, match)
		if err != nil || !match(b) {
			return nil, errFrame
		}
		return b[6 : 6+n], nil
	}
	p, err := field(0x0e, 0, 1)
	if err != nil || p[0] > 3 {
		return c, errFrame
	}
	header, err := field(8, 0, 6)
	if err != nil || header[2] < 1 || header[2] > 8 || header[4] >= header[2] {
		return c, errFrame
	}
	for i := 0; i < 6; i += 2 {
		if header[i]+header[i+1] != 0x55 {
			return c, errFrame
		}
	}
	c.profile, c.rate = p[0], header[0]
	b, err := field(8, 12+4*header[4], 4)
	if err != nil || sumBytes(b) != 0x55 || b[2]&0x33 != 0 {
		return c, errFrame
	}
	c.count, c.stage = header[2], header[4]
	c.dpi[c.stage] = lamzuLegacyDPI(b)
	return c, nil
}

// 在 HID 边界只接受按当前快照重新编码的完整报文。只允许当前档或单个回报率字段变化。
func (m *lamzuMouse) validWrite(q []byte) bool {
	p := lamzuMice[m.key].protocol
	c := m.config
	if c.count == 0 || c.stage >= c.count || c.count > 8 {
		return false
	}
	if !m.capabilities.RateReadOnly {
		for _, hz := range m.capabilities.PollRates {
			c.rate = lamzuRateCode(m.key, hz)
			if bytes.Equal(q, lamzuWritePacket(p, c, false)) {
				return true
			}
		}
	}
	if m.capabilities.DPIReadOnly {
		return false
	}
	c = m.config
	var v dpiValue
	switch p {
	case lamzuAurora:
		if len(q) != 65 || c.count > 5 {
			return false
		}
		b := q[9+4*c.stage:]
		v = dpiValue{int(binary.BigEndian.Uint16(b)), int(binary.BigEndian.Uint16(b[2:]))}
	case compX, compXSplit:
		if len(q) != 17 {
			return false
		}
		v = lamzuLegacyDPI(q[6:10])
	default:
		return false
	}
	maxDPI, _ := lamzuLimits(m.key)
	if !validLamzuDPI(v, maxDPI) || (!m.capabilities.SeparateAxes && v.X != v.Y) {
		return false
	}
	c.dpi[c.stage] = v
	return bytes.Equal(q, lamzuWritePacket(p, c, true))
}

func lamzuLegacyDPI(b []byte) dpiValue {
	return dpiValue{(int(b[0]) + 256*int(b[2]>>2&3) + 1) * 50, (int(b[1]) + 256*int(b[2]>>6) + 1) * 50}
}
