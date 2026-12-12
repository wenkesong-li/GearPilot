package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

// GPW5 的实时控制接口可能应答成功却不改变传感器，或返回上一次的值。
// 板载模式下只读当前配置，不切换模式、写扇区或把默认 DPI 档位当作实时值。
type gpw5Profile struct {
	rate int
	dpi  dpiValue
}

func (m *logitechMouse) prepareGPW5() {
	const reason = "GPW5 的固件回读可能滞后，暂不开放写入或同步"
	m.features.DPIReadOnly, m.features.RateReadOnly = true, true
	if m.features.DPIReason == "" {
		m.features.DPIReason = reason
	}
	if m.features.RateReason == "" {
		m.features.RateReason = reason
	}
	// 该型号 1004 的 getStatus 第一个字节是百分比，部分版本不报告精度位。
	if m.batteryFeature == 0x1004 && len(m.batteryCaps) >= 2 {
		m.batteryCaps[1] |= 2
	}
	if profile, slot := m.readGPW5Profile(); profile != nil {
		m.superstrikeProfile = profile
		note := fmt.Sprintf("板载配置 %d · 读取配置中的回报率", slot)
		if profile.dpi.X > 0 {
			note += "和 X/Y DPI"
		} else {
			note += "，DPI 为固件报告值"
		}
		m.features.Notes = append(m.features.Notes, note)
		return
	}
	m.features.Notes = append(m.features.Notes, "DPI 和回报率为固件报告值，切换配置后可能滞后")
}

func (m *logitechMouse) readGPW5Profile() (*gpw5Profile, byte) {
	idx, e := m.feature(0x8100)
	if e != nil {
		return nil, 0
	}
	mode, e := m.call(idx, 0x20)
	if e != nil || mode[0] != 1 {
		return nil, 0
	}
	info, e := m.call(idx, 0)
	if e != nil || len(info) < 9 || info[0] != 1 || info[3] != 5 || binary.BigEndian.Uint16(info[7:]) != 255 {
		return nil, 0
	}
	sector, e := m.call(idx, 0x40)
	if e != nil || sector[0] > 1 || sector[1] < 1 || sector[1] > info[3] {
		return nil, 0
	}
	// 0x50 是内存读取，固定取偏移 0 的 16 字节。
	data, e := m.call(idx, 0x50, sector[0], sector[1], 0, 0)
	if e != nil || len(data) != 16 || data[0] > 6 {
		return nil, 0
	}
	current, e := m.call(idx, 0x40)
	if e != nil || !bytes.Equal(current[:2], sector[:2]) {
		return nil, 0
	}
	rate := 125 << data[0]
	if _, ok := m.rateCodes[rate]; !ok {
		return nil, 0
	}
	profile := &gpw5Profile{rate: rate}
	// 出厂 ROM 和五字节一档的配置只记录默认档位。仅在已配置的双轴布局读 9..12。
	if sector[0] == 0 && data[8]&2 == 0 && data[13]&2 == 0 {
		x, y := int(binary.LittleEndian.Uint16(data[9:])), int(binary.LittleEndian.Uint16(data[11:]))
		if m.features.SeparateAxes && logitechDPIAllowed(x, m.xRanges) && logitechDPIAllowed(y, m.yRanges) {
			profile.dpi = dpiValue{x, y}
		}
	}
	return profile, sector[1]
}
