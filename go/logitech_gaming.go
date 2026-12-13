package main

import (
	"strings"
	"time"
)

// 无线型号来自 HID++ 0003 或已配对槽位。共用接收器的 USB PID 不能命名鼠标。
var logitechWiredNames = map[uint16]string{
	0xc088: "G PRO Wireless (GPW1)",
	0xc094: "PRO X SUPERLIGHT (GPW2)",
	0xc09b: "PRO X SUPERLIGHT 2 (GPW3)",
	0xc09a: "PRO 2 LIGHTSPEED (GPW4)",
	0xc09f: "PRO X SUPERLIGHT 2c (GPW4)",
	0xc0a0: "PRO X SUPERLIGHT 2 DEX (GPW4)",
	0xc0a8: "GPW5 · PRO X2 SUPERSTRIKE",
	0xc0a9: "PRO X3 SUPERSTRIKE",
	0xc07d: "G502 Proteus Core", 0xc07e: "G402 Hyperion Fury", 0xc07f: "G302 Daedalus Prime",
	0xc080: "G303 Daedalus Apex", 0xc081: "G900 Chaos Spectrum", 0xc083: "G403",
	0xc084: "G203 Prodigy", 0xc085: "G Pro", 0xc089: "G102 LIGHTSYNC",
	0xc08c: "G Pro HERO", 0xc08e: "MX518 Legendary", 0xc092: "G203 LIGHTSYNC",
	0xc09d: "G102 LIGHTSYNC", 0xc332: "G502 Proteus Spectrum",
	0xc082: "G403 Wireless", 0xc086: "G903 LIGHTSPEED", 0xc087: "G703",
	0xc08b: "G502 HERO", 0xc08d: "G502 LIGHTSPEED", 0xc08f: "G403 HERO",
	0xc090: "G703 HERO", 0xc091: "G903 HERO", 0xc095: "G502 X PLUS",
	0xc096: "G705", 0xc097: "G303 Shroud Edition", 0xc098: "G502 X LIGHTSPEED",
	0xc099: "G502 X", 0xc0a7: "G304 X / G305 X LIGHTSPEED",
}

var logitechWirelessNames = map[uint16]string{
	0x4079: logitechWiredNames[0xc088], 0x4093: logitechWiredNames[0xc094],
	0x40a9: logitechWiredNames[0xc09b], 0x40b8: logitechWiredNames[0xc0a0],
	0x40bd: logitechWiredNames[0xc0a8], 0x40bc: logitechWiredNames[0xc0a7],
}

func logitechCollection(pid, page, usage uint16, bluetooth bool) bool {
	if !bluetooth && (pid == 0xc54f || pid == 0xc0a9) && page == 0xff43 {
		return usage == 0x0301 || usage == 0x0302
	}
	return hidppUsage(page, usage, bluetooth)
}

func (m *logitechMouse) gamingName(usbPID, pairedPID uint16) string {
	name := strings.NewReplacer(" ", "", "-", "", "_", "", "™", "", "®", "").Replace(strings.ToUpper(m.Name))
	if strings.Contains(name, "SUPERLIGHT2SE") {
		return "PRO X SUPERLIGHT 2 SE"
	}
	for _, name := range []string{logitechWiredNames[usbPID], logitechWiredNames[m.wiredID], logitechWirelessNames[m.wirelessID]} {
		if name != "" {
			return name
		}
	}
	// 部分 GPW5 的固件名称含两个连续的 I。
	if strings.Contains(name, "X2SUPERSTRIKE") || strings.Contains(name, "X2SUPERSTRIIKE") {
		return logitechWiredNames[0xc0a8]
	}
	switch strings.TrimPrefix(name, "LOGITECH") {
	case "GPROWIRELESS", "PROWIRELESS", "PROWIRELESSGAMINGMOUSE", "GPROWIRELESSGAMINGMOUSE":
		return logitechWiredNames[0xc088]
	case "PROXSUPERLIGHT", "GPROXSUPERLIGHT":
		return logitechWiredNames[0xc094]
	case "PROXSUPERLIGHT2", "GPROXSUPERLIGHT2":
		return logitechWiredNames[0xc09b]
	case "PROXSUPERLIGHT2C", "GPROXSUPERLIGHT2C":
		return logitechWiredNames[0xc09f]
	case "PROXSUPERLIGHT2DEX", "GPROXSUPERLIGHT2DEX":
		return logitechWiredNames[0xc0a0]
	case "PRO2LIGHTSPEED", "GPRO2LIGHTSPEED":
		return logitechWiredNames[0xc09a]
	}
	if m.Name == "Logitech HID++ 设备" || m.Name == "" {
		return logitechWirelessNames[pairedPID]
	}
	return m.Name
}

// 新款 LIGHTSPEED 的短报告和长报告可能位于不同集合。只在探测阶段尝试另一种长度。
type logitechLongTransport struct{ hidppTransport }

func (t logitechLongTransport) Exchange(q []byte, match func([]byte) bool, timeout time.Duration) ([]byte, error) {
	if len(q) == 7 && q[0] == 0x10 && q[2] < 0x80 {
		long := make([]byte, 20)
		copy(long, q)
		long[0] = 0x11
		q = long
	}
	return t.hidppTransport.Exchange(q, match, timeout)
}

func probeLogitechEndpoint(t hidppTransport, pid uint16, address byte, keyboardHint bool) (*logitechMouse, error) {
	_, receiver := logitechReceiver(pid)
	switch pid {
	case 0xc54d, 0xc54f, 0xc0a8, 0xc0a9, 0xc09b, 0xc09f, 0xc0a0:
		m, err := probeLogitechAt(logitechLongTransport{t}, address, !receiver, keyboardHint)
		if err == nil {
			return m, err
		}
	}
	return probeLogitechAt(t, address, !receiver, keyboardHint)
}
