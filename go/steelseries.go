package main

import (
	"errors"
	"strings"
)

const steelVID = 0x1038

type steelModel struct {
	name, connection string
	mi, command      byte
}

// Rivalcfg 的 endpoint 指 USB 接口号。仅声明已核对的电量查询。
var steelModels = func() map[uint16]steelModel {
	models := map[uint16]steelModel{
		0x1726: {"Rival 650 Wireless", "无线接收器", 0, 0xaa},
		0x172b: {"Rival 650 Wireless", "有线", 0, 0xaa},
		0x1830: {"Rival 3 Wireless", "无线接收器", 3, 0xaa},
		0x1872: {"Rival 3 Wireless Gen 2", "无线接收器", 3, 0xaa},
	}
	for _, p := range []struct {
		rx, wired uint16
		name      string
	}{
		{0x1838, 0x183a, "Aerox 3 Wireless"},
		{0x1878, 0x187a, "Aerox 3 Wireless CS2 Dragon Lore"},
		{0x1852, 0x1854, "Aerox 5 Wireless"},
		{0x185c, 0x185e, "Aerox 5 Wireless Destiny 2"},
		{0x1860, 0x1862, "Aerox 5 Wireless Diablo IV"},
		{0x1858, 0x185a, "Aerox 9 Wireless"},
		{0x1874, 0x1876, "Aerox 9 Wireless WoW"},
		{0x1840, 0x1842, "Prime Wireless"},
		{0x1848, 0x184a, "Prime Mini Wireless"},
	} {
		models[p.rx] = steelModel{p.name, "无线接收器", 3, 0xd2}
		models[p.wired] = steelModel{p.name, "有线", 3, 0x92}
	}
	return models
}()

func steelQuery(pid uint16) []byte {
	switch steelModels[pid].command {
	case 0xaa:
		return []byte{0xaa, 1}
	case 0x92, 0xd2:
		return []byte{steelModels[pid].command}
	}
	return nil
}

func steelBattery(pid uint16, b []byte) (reading, error) {
	switch steelModels[pid].command {
	case 0xaa:
		if len(b) < 3 || b[0] > 100 {
			return reading{}, errFrame
		}
		return reading{Percent: int(b[0]), ChargeKnown: true, Charging: b[2] != 0}, nil
	case 0x92, 0xd2:
		if len(b) < 2 {
			return reading{}, errFrame
		}
		level := int(b[1] & 0x7f)
		if level == 0 {
			return reading{}, errAsleep
		}
		if level > 21 {
			return reading{}, errFrame
		}
		return reading{Percent: (level - 1) * 5, ChargeKnown: true, Charging: b[1]&0x80 != 0}, nil
	}
	return reading{}, errUnsupported
}

var errSteelReadOnly = errors.New("赛睿当前仅开放电量和充电状态查询。")

type steelBackend struct{ read func() (reading, error) }

func (s steelBackend) Features() mouseFeatures {
	reason := errSteelReadOnly.Error()
	return mouseFeatures{Battery: true, DPIReadOnly: true, RateReadOnly: true, DPIReason: reason, RateReason: reason, Notes: []string{"赛睿实验性支持，尚无真机验证。"}}
}
func (s steelBackend) ReadBattery() (reading, error) { return s.read() }
func (steelBackend) ReadDPI() (dpiValue, error)      { return dpiValue{}, errSteelReadOnly }
func (steelBackend) ReadRate() (int, error)          { return 0, errSteelReadOnly }
func (steelBackend) SetDPI(dpiValue) (dpiValue, bool, error) {
	return dpiValue{}, false, errSteelReadOnly
}
func (steelBackend) SetRate(int) (int, bool, error) { return 0, false, errSteelReadOnly }
func (steelBackend) Close() error                   { return nil }

func hasUSBInterface(path, mi string) bool {
	parts := strings.SplitN(strings.ToLower(path), "#", 3)
	if len(parts) < 3 {
		return false
	}
	for _, field := range strings.Split(parts[1], "&") {
		if field == mi {
			return true
		}
	}
	return false
}
func razerInterface(pid uint16, path string) bool {
	return (pid != 0xe5 && pid != 0xe6) || hasUSBInterface(path, "mi_03")
}
