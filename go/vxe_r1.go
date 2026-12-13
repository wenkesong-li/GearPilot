package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"
)

// 接收器只决定传输方式。F58E 同时配套 R1、SE、SE+，需要另查 CID/MID。
// 1085 实测电量格式见 ivancacic/vxe-battery-tray 的 PROTOCOL.md。
// 配置行见 mAbhishek0/vxe-r1se-plus-driver-decomp 的实机验证第 6 节。
func r1Receiver(key usbID) bool {
	return key == (usbID{0x373b, 0x1085}) || key == (usbID{0x3554, 0xf58e})
}

func r1PowerDevice(key usbID) bool {
	return r1Receiver(key) || key == (usbID{0x3554, 0xf58f}) || key == (usbID{0x373b, 0x10c9})
}

func r1Packet(cmd, addr, n byte, payload []byte) []byte {
	q := make([]byte, 17)
	q[0], q[1], q[4], q[5] = 8, cmd, addr, n
	copy(q[6:16], payload)
	q[16] = 0x55 - sumBytes(q[:16])
	return q
}

func r1PairAddress(addr byte) bool {
	return addr >= 12 && addr <= 36 && (addr-12)%8 == 0
}

func validR1Read(key usbID, q []byte) bool {
	if !r1PowerDevice(key) || len(q) != 17 || !bytes.Equal(q, r1Packet(q[1], q[4], q[5], nil)) {
		return false
	}
	switch q[1] {
	case 4:
		return q[4] == 0 && q[5] == 0
	case 3, 0x10:
		return r1Receiver(key) && q[4] == 0 && q[5] == 0
	case 8:
		return r1Receiver(key) && (q[4] == 0 && q[5] == 10 || r1PairAddress(q[4]) && q[5] == 8)
	}
	return false
}

// Windows 通常包含报告编号。有的传输层只返回 16 字节负载，仍要按含编号的整帧校验。
func r1Response(q, b []byte) []byte {
	if len(q) != 17 {
		return nil
	}
	if len(b) == 16 {
		b = append([]byte{8}, b...)
	}
	if len(b) != 17 || b[0] != 8 || b[1] != q[1] || b[2] != 0 || b[3] != 0 || b[4] != q[4] ||
		b[5] > 10 || sumBytes(b) != 0x55 || bytes.Equal(b, q) {
		return nil
	}
	switch q[1] {
	case 3:
		if b[5] < 1 || b[6] > 1 {
			return nil
		}
	case 4:
		// 1085 部分回复只声明百分比和充电位，电压仍在其后的固定位置。
		if b[6] > 100 || (b[6] == 0 && b[7] == 0 && b[8] == 0 && b[9] == 0) {
			return nil
		}
		if b[5] == 0 {
			mv := int(b[8])<<8 | int(b[9])
			if mv < 2000 || mv > 5000 {
				return nil
			}
		}
	case 0x10:
		if b[5] < 2 {
			return nil
		}
	case 8:
		if b[5] != q[5] {
			return nil
		}
	default:
		return nil
	}
	return b
}

func r1Query(read reportReader, cmd, addr, n byte) ([]byte, error) {
	q := r1Packet(cmd, addr, n, nil)
	var rejected bool
	b, err := read(q, func(b []byte) bool {
		if r1Response(q, b) != nil {
			return true
		}
		if (len(b) == 17 && b[0] == 8 && b[1] == cmd && !bytes.Equal(b, q)) ||
			(len(b) == 16 && b[0] == cmd && !bytes.Equal(b, q[1:])) {
			rejected = true
		}
		return false
	})
	if err != nil {
		if rejected {
			return nil, fmt.Errorf("接收器已回复，但命令 0x%02X 的数据未通过校验", cmd)
		}
		return nil, err
	}
	resp := r1Response(q, b)
	if resp == nil {
		return nil, errFrame
	}
	if cmd == 4 && resp[5] != 1 {
		return resp[6:16], nil
	}
	return resp[6 : 6+resp[5]], nil
}

func r1Battery(read reportReader) (reading, error) {
	b, err := r1Query(read, 4, 0, 0)
	if err != nil {
		return reading{}, err
	}
	if len(b) == 1 {
		return batteryValue(b[0], 0xff)
	}
	r, err := batteryValue(b[0], b[1])
	if mv := int(b[2])<<8 | int(b[3]); mv >= 2000 && mv <= 5000 {
		r.VoltageMV = mv
	}
	return r, err
}

type r1Identity struct {
	cid, mid byte
	uid      [4]byte
}

func r1Model(read reportReader) (r1Identity, string, error) {
	b, err := r1Query(read, 0x10, 0, 0)
	if err != nil {
		return r1Identity{}, "", err
	}
	id := r1Identity{cid: b[0], mid: b[1]}
	if len(b) == 10 {
		copy(id.uid[:], b[6:10])
	}
	if id.cid == 2 {
		switch id.mid {
		case 29, 30:
			return id, "VXE R1 SE", nil
		case 31, 32, 116:
			return id, "VXE R1 SE+", nil
		}
	}
	return id, "", errUnsupported
}

type r1Config struct {
	system [10]byte
	pair   [8]byte
}

func (c r1Config) address() byte { return 12 + (c.system[4]/2)*8 }
func (c *r1Config) current() []byte {
	offset := int(c.system[4]%2) * 4
	return c.pair[offset : offset+4]
}

func r1Rate(code byte) int {
	switch code {
	case 1, 2, 4, 8:
		return 1000 / int(code)
	}
	return 0
}

func validR1System(b []byte) bool {
	return len(b) == 10 && b[0]+b[1] == 0x55 && b[2]+b[3] == 0x55 && b[4]+b[5] == 0x55 &&
		b[2] > 0 && b[2] <= 8 && b[4] < b[2]
}

func validR1RateBlock(b []byte) bool {
	return validR1System(b) && r1Rate(b[0]) != 0 && (bytes.Equal(b[6:], []byte{0, 0, 0, 0}) ||
		b[6]+b[7] == 0x55 && b[8]+b[9] == 0x55)
}

// 两个相邻档位共享一行。读取前后复核当前索引，防止按下鼠标的 DPI 键后写错档位。
func readR1Config(read reportReader) (r1Config, error) {
	var c r1Config
	b, err := r1Query(read, 8, 0, 10)
	if err != nil || !validR1System(b) {
		return c, errors.New("无法校验 VXE 配置，请唤醒鼠标或退出 ATK HUB 后刷新")
	}
	copy(c.system[:], b)
	pair, pairErr := r1Query(read, 8, c.address(), 8)
	again, err := r1Query(read, 8, 0, 10)
	if err != nil || !bytes.Equal(again, b) {
		return r1Config{}, errors.New("读取期间 VXE 配置发生变化，请刷新")
	}
	if pairErr == nil {
		copy(c.pair[:], pair)
	}
	return c, nil
}

func validR1Write(key usbID, q []byte) bool {
	if !r1Receiver(key) || len(q) != 17 || q[0] != 8 || q[1] != 7 || q[2] != 0 || q[3] != 0 || sumBytes(q) != 0x55 {
		return false
	}
	if q[4] == 0 && q[5] == 10 {
		return validR1RateBlock(q[6:16])
	}
	return r1PairAddress(q[4]) && q[5] == 8 && sumBytes(q[6:10]) == 0x55 && sumBytes(q[10:14]) == 0x55 && q[14] == 0 && q[15] == 0
}

type r1Mouse struct {
	mouseSnapshot
	key        usbID
	identity   r1Identity
	config     r1Config
	read       reportReader
	write      func([]byte) error
	release    func() error
	batteryErr error
}

func (m *r1Mouse) ReadBattery() (reading, error) { return m.battery, m.batteryErr }
func (m *r1Mouse) Close() error {
	if m.release == nil {
		return nil
	}
	release := m.release
	m.release = nil
	return release()
}

func (m *r1Mouse) loadConfig() {
	const note = "实验性支持。修改 DPI 会覆盖当前档位，其他档位保持不变。请先退出 ATK HUB，避免同时修改。"
	c, err := readR1Config(m.read)
	if err != nil {
		m.capabilities.DPIReason, m.capabilities.RateReason = err.Error(), err.Error()
		return
	}
	m.config = c
	f := &m.capabilities
	f.Notes = []string{note}
	m.rate = r1Rate(c.system[0])
	if validR1RateBlock(c.system[:]) {
		f.PollRates = []int{125, 250, 500, 1000}
		f.RateReadOnly, f.RateReason = false, ""
	} else {
		f.RateReason = "无法校验回报率配置，已禁止覆盖"
	}
	v, ok := decodeR1DPI(c.current())
	if !ok {
		f.DPIReason = "无法校验当前 DPI 档位，请退出 ATK HUB 后刷新"
		return
	}
	m.dpi = v
	f.SeparateAxes = true
	f.DPIRanges = []dpiRange{{200, 10000, 50}, {10100, 18000, 100}}
	if sumBytes(c.pair[:4]) != 0x55 || sumBytes(c.pair[4:]) != 0x55 {
		f.DPIReason = "相邻 DPI 档位校验失败，已禁止覆盖"
		return
	}
	f.DPIReadOnly, f.DPIReason = false, ""
}

// 电量与设置独立探测。休眠接收器可能还留着上次的配置，必须确认在线后才能读取。
func probeR1(id string, key usbID, p usbMouseProfile, read reportReader, write func([]byte) error, release func() error) device {
	m := &r1Mouse{key: key, read: read, write: write, release: release}
	m.capabilities = mouseFeatures{Battery: true, DPIReadOnly: true, RateReadOnly: true}
	var online bool
	if r1Receiver(key) {
		if state, err := r1Query(read, 3, 0, 0); err == nil {
			if state[0] == 0 {
				return extraIdentification(id, key, p, "VXE 接收器已连接，鼠标未在线。请移动鼠标，确认处于 2.4G 模式后刷新。", true)
			}
			online = true
		}
	}
	m.battery, m.batteryErr = r1Battery(read)
	if m.batteryErr != nil {
		// 唤醒首包可能丢失。只重试只读查询，不重发设置。
		m.battery, m.batteryErr = r1Battery(read)
	}
	if m.batteryErr != nil {
		reason := "VXE 电量读取失败，请移动鼠标并退出 ATK HUB 或网页驱动后刷新。" + m.batteryErr.Error()
		if !online {
			return extraIdentification(id, key, p, reason, true)
		}
		m.batteryErr = errors.New(reason)
		m.capabilities.BatteryReason = reason
	}
	reason := "此接口仅支持电量监测"
	m.capabilities.DPIReason, m.capabilities.RateReason = reason, reason
	if r1Receiver(key) {
		ident, name, err := r1Model(read)
		if err == nil {
			p.name = name
			m.identity = ident
			id += fmt.Sprintf("#model=%02x:%02x", ident.cid, ident.mid)
			// 接收器可重新配对。用局部摘要区分同型号的鼠标，不向界面传递原始 UID。
			if ident.uid != [4]byte{} {
				digest := sha256.Sum256(append([]byte(id), ident.uid[:]...))
				id += fmt.Sprintf("-%x", digest[:8])
			}
			m.loadConfig()
		} else {
			reason = "未确认 R1 SE / SE+ 型号，已停用设置。请唤醒鼠标并退出 ATK HUB 后刷新。"
			if err == errUnsupported {
				reason = fmt.Sprintf("当前接收器回复的型号 %d,%d 尚未适配，仅显示电量。", ident.cid, ident.mid)
			}
			m.capabilities.DPIReason, m.capabilities.RateReason = reason, reason
		}
	}
	d := extraIdentification(id, key, p, "", false)
	d.Info.Kind, d.Info.Battery, d.Caps, d.Backend = "鼠标", true, nil, m
	return d
}

func (m *r1Mouse) verify() error {
	if m.release == nil || m.write == nil || !r1Receiver(m.key) {
		return errUnsupported
	}
	state, err := r1Query(m.read, 3, 0, 0)
	if err == nil && state[0] == 0 {
		return errors.New("VXE 鼠标已离线")
	}
	if err != nil {
		if _, err = r1Battery(m.read); err != nil {
			return errors.New("无法确认 VXE 鼠标在线")
		}
	}
	fresh, _, err := r1Model(m.read)
	if err != nil || fresh != m.identity {
		return errors.New("VXE 设备身份变化或无法确认，请刷新")
	}
	return nil
}

func (m *r1Mouse) apply(next r1Config, dpi bool) (bool, error) {
	if err := m.verify(); err != nil {
		return false, err
	}
	current, err := readR1Config(m.read)
	if err != nil || current != m.config {
		return false, errors.New("VXE 配置已改变或无法核对，未写入，请刷新")
	}
	if next == current {
		return false, nil
	}
	q := r1Packet(7, 0, 10, next.system[:])
	if dpi {
		q = r1Packet(7, next.address(), 8, next.pair[:])
	}
	if !validR1Write(m.key, q) {
		return false, errUnsupported
	}
	if err = m.write(q); err != nil {
		return false, fmt.Errorf("VXE 发送结果未确认，未重试：%w", err)
	}
	for _, wait := range []time.Duration{60, 100, 150} {
		time.Sleep(wait * time.Millisecond)
		after, err := readR1Config(m.read)
		if err != nil {
			break
		}
		if after == next {
			if err = m.verify(); err != nil {
				return true, err
			}
			m.config = after
			return true, nil
		}
		if after != current {
			break
		}
	}
	return true, errors.New("VXE 写入后未能核对完整配置，请刷新，勿重复写入")
}

func (m *r1Mouse) SetDPI(want dpiValue) (dpiValue, bool, error) {
	if m.capabilities.DPIReadOnly {
		return m.dpi, false, errors.New(m.capabilities.DPIReason)
	}
	stage, ok := encodeR1DPI(want)
	if !ok {
		return m.dpi, false, errors.New("VXE R1 SE 系列支持 200–10000 DPI（步长 50）和 10100–18000 DPI（步长 100）")
	}
	next := m.config
	copy(next.current(), stage[:])
	changed, err := m.apply(next, true)
	if err == nil {
		m.dpi = want
	}
	return m.dpi, changed, err
}

func (m *r1Mouse) SetRate(want int) (int, bool, error) {
	if m.capabilities.RateReadOnly {
		return m.rate, false, errors.New(m.capabilities.RateReason)
	}
	if want != 125 && want != 250 && want != 500 && want != 1000 {
		return m.rate, false, errors.New("VXE 1K 接收器仅支持 125、250、500 或 1000 Hz")
	}
	next := m.config
	next.system[0] = byte(1000 / want)
	next.system[1] = 0x55 - next.system[0]
	changed, err := m.apply(next, false)
	if err == nil {
		m.rate = want
	}
	return m.rate, changed, err
}
