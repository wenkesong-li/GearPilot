package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"time"
)

// GPW2 的 8100 格式 4 使用五个小端 DPI 值，切换索引不会重写板载扇区。
// 参考 libratbag/src/hidpp20.c 和 OpenMouse 的 logitech-onboard-profiles。
type gpw2Profile struct {
	sector [2]byte
	active byte
	slots  [5]int
}

// 只使用 0003 返回的实际型号。接收器 PID 和 USB 产品名都不能授权模式切换。
func (m *logitechMouse) gpwModeModel() uint16 {
	pid := m.wiredID
	var wirelessModel uint16
	switch m.wirelessID {
	case 0x4079:
		wirelessModel = 0xc088
	case 0x4093:
		wirelessModel = 0xc094
	case 0x40a9:
		wirelessModel = 0xc09b
	case 0x40b8:
		wirelessModel = 0xc0a0
	case 0x40bd:
		return 0
	}
	if pid == 0 {
		pid = wirelessModel
	}
	if wirelessModel != 0 && pid != wirelessModel {
		return 0
	}
	switch pid {
	case 0xc088, 0xc094:
		if m.dpiFeature == 0x2201 {
			return pid
		}
	case 0xc09b, 0xc09f, 0xc0a0:
		if m.dpiFeature == 0x2202 {
			return pid
		}
	case 0xc09a:
		if m.dpiFeature == 0x2201 || m.dpiFeature == 0x2202 {
			return pid
		}
	}
	return 0
}

func (m *logitechMouse) gpwControl() (byte, byte, error) {
	if !m.IsMouse || m.identity == "" || m.gpwModeModel() == 0 {
		return 0, 0, errors.New("未确认鼠标的控制接口")
	}
	idx, err := m.feature(0x8100)
	if err != nil {
		return 0, 0, err
	}
	mode, err := m.call(idx, 0x20)
	if err != nil {
		return 0, 0, err
	}
	if mode[0] != 1 && mode[0] != 2 {
		return 0, 0, errors.New("未知鼠标控制模式")
	}
	return idx, mode[0], nil
}

func (m *logitechMouse) gpw2Slots(idx byte) (gpw2Profile, error) {
	var result gpw2Profile
	info, err := m.call(idx, 0)
	if err != nil {
		return result, err
	}
	if len(info) < 9 || info[0] != 1 || info[1] != 4 || info[3] != 5 || binary.BigEndian.Uint16(info[7:]) != 255 {
		return result, errFrame
	}
	sector, err := m.call(idx, 0x40)
	if err != nil {
		return result, err
	}
	if sector[0] > 1 || sector[1] < 1 || sector[1] > info[3] {
		return result, errFrame
	}
	copy(result.sector[:], sector)
	data, err := m.call(idx, 0x50, sector[0], sector[1], 0, 0)
	if err != nil {
		return result, err
	}
	if len(data) != 16 {
		return result, errFrame
	}
	for i := range result.slots {
		value := int(binary.LittleEndian.Uint16(data[3+2*i:]))
		if value != 0 && value != 0xffff {
			if !logitechDPIAllowed(value, m.xRanges) {
				return result, errFrame
			}
			result.slots[i] = value
		}
	}
	active, err := m.call(idx, 0xb0)
	if err != nil {
		return result, err
	}
	result.active = active[0]
	if int(result.active) >= len(result.slots) || result.slots[result.active] == 0 {
		return result, errFrame
	}
	check, err := m.call(idx, 0x40)
	if err != nil {
		return result, err
	}
	if check[0] != sector[0] || check[1] != sector[1] {
		return result, errors.New("板载配置已切换，请刷新")
	}
	return result, nil
}

func (m *logitechMouse) prepareGPWControl() {
	if m.features.DPIReadOnly || m.dpiErr != nil {
		return
	}
	idx, mode, err := m.gpwControl()
	if err != nil {
		if !errors.Is(err, errHIDPPFeature) {
			m.features.DPIReadOnly, m.features.RateReadOnly = true, true
			m.features.DPIReason = "未确认 GPW 控制模式，请刷新"
			m.features.RateReason = m.features.DPIReason
		}
		return
	}
	m.features.ControlMode = "host"
	if mode == 2 {
		return
	}
	m.features.ControlMode = "onboard"
	m.features.RateReadOnly = true
	m.features.RateReason = "请切换到主机模式后设置回报率"
	// 仅 GPW2 读取格式 4 的板载档位。
	if m.gpwModeModel() != 0xc094 {
		m.features.DPIReadOnly = true
		m.features.DPIReason = "请切换到主机模式后设置 DPI"
		return
	}
	profile, err := m.gpw2Slots(idx)
	if err != nil {
		m.features.DPIReadOnly = true
		m.features.DPIReason = "无法确认板载档位，可切换到主机模式后设置"
		return
	}
	m.gpw2 = &profile
	m.features.DPIRanges = nil
	for _, value := range profile.slots {
		if value != 0 && !logitechDPIAllowed(value, m.features.DPIRanges) {
			m.features.DPIRanges = append(m.features.DPIRanges, dpiRange{value, value, 1})
		}
	}
	m.features.Notes = append(m.features.Notes, "板载模式仅切换现有档位。需要自定义 DPI 时，请点击主界面的板载模式按钮切换到主机模式。")
}

func (m *logitechMouse) setGPW2Slot(want dpiValue) (dpiValue, bool, error) {
	before := m.gpw2.slots[m.gpw2.active]
	current := dpiValue{before, before}
	slot := -1
	for i, value := range m.gpw2.slots {
		if value == want.X {
			slot = i
			break
		}
	}
	if slot < 0 || want.X != want.Y {
		return current, false, errors.New("目标不在当前板载档位中，请先切换到主机模式")
	}
	if err := m.verifyWriteIdentity(); err != nil {
		return current, false, err
	}
	idx, mode, err := m.gpwControl()
	if err != nil || mode != 1 {
		return current, false, errors.New("GPW2 模式已变化，请刷新")
	}
	profile, err := m.gpw2Slots(idx)
	if err != nil || profile != *m.gpw2 {
		return current, false, errors.New("GPW2 板载配置已变化，请刷新")
	}
	live, _, err := m.readDPI()
	if err != nil || live != current {
		return current, false, errors.New("实时 DPI 与当前板载档位不符，请刷新或切换到主机模式")
	}
	if current == want {
		return current, false, nil
	}
	if _, err = m.call(idx, 0xc0, byte(slot)); err != nil {
		return current, false, fmt.Errorf("切换板载 DPI 档位结果未确认，未重试：%w", err)
	}
	for i := 0; i < 3; i++ {
		if i > 0 {
			time.Sleep(45 * time.Millisecond)
		}
		active, e := m.call(idx, 0xb0)
		if e != nil || int(active[0]) != slot {
			continue
		}
		live, _, e := m.readDPI()
		if e != nil || live != want {
			continue
		}
		confirmed, e := m.gpw2Slots(idx)
		if e == nil && confirmed.sector == profile.sector && confirmed.slots == profile.slots && int(confirmed.active) == slot {
			m.gpw2 = &confirmed
			return live, true, nil
		}
	}
	return current, true, errors.New("GPW2 未确认目标档位和实际 DPI，请刷新核对")
}

// 模式切换只能由单独的界面确认触发，扫描、同步、恢复和普通改值均不会隐式调用。
func (m *logitechMouse) changeGPWMode(want byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.features.ControlMode == "" || (want != 1 && want != 2) {
		return errUnsupported
	}
	if err := m.verifyWriteIdentity(); err != nil {
		return err
	}
	idx, mode, err := m.gpwControl()
	if err != nil {
		return err
	}
	if mode == want {
		return nil
	}
	if _, err = m.call(idx, 0x10, want); err != nil {
		return fmt.Errorf("切换控制模式结果未确认，请刷新：%w", err)
	}
	for i := 0; i < 3; i++ {
		if i > 0 {
			time.Sleep(60 * time.Millisecond)
		}
		fresh, actual, e := m.gpwControl()
		if e == nil && fresh == idx && actual == want {
			return nil
		}
	}
	return errors.New("未确认鼠标控制模式，请关闭占用设备的 G HUB 后刷新")
}

func (s *guiService) setControlMode(id string, want byte) error {
	if err := s.begin(); err != nil {
		return err
	}
	defer s.mu.Unlock()
	ds, err := s.enumerate()
	defer closeDevices(ds)
	if err != nil {
		return err
	}
	d, err := guiSelectDevice(ds, id)
	if err != nil {
		return err
	}
	m, ok := d.Backend.(*logitechMouse)
	if !ok {
		return errUnsupported
	}
	return m.changeGPWMode(want)
}
