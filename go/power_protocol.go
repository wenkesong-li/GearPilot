package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strings"
	"sync/atomic"
)

// 所有 HID 缓冲区包含 Windows 的报告 ID（未编号也保留首字节 0）。
// 读数验证完即释放句柄。快照无写接口，不能用来设置鼠标或键盘。
func powerDevice(id string, key usbID, m powerModel, connection string, r reading, note string) device {
	const reason = "当前连接仅支持电量监测"
	f := mouseFeatures{Battery: true, DPIReadOnly: true, RateReadOnly: true, DPIReason: reason, RateReason: reason, Notes: []string{note}}
	return device{ID: id, VID: key.vid, PID: key.pid, Vendor: m.vendor,
		Info:    modelInfo{Name: m.name, Kind: m.kind, Connection: connection, Battery: true},
		Backend: &mouseSnapshot{battery: r, capabilities: f}}
}

// 只为已确认型号的电量接口保留离线行，不能据此开放写入。
func unavailablePower(id string, key usbID, m powerModel) device {
	conn := "无线接收器"
	if m.wired {
		conn = "有线"
	}
	reason := "未收到有效电量，请唤醒设备或关闭占用接口的软件后刷新。"
	return device{ID: id, VID: key.vid, PID: key.pid, Vendor: m.vendor, Info: modelInfo{Name: m.name, Kind: m.kind, Connection: conn},
		Caps: &mouseFeatures{DiscoveryFailed: true, DPIReadOnly: true, RateReadOnly: true, BatteryReason: reason, DPIReason: reason, RateReason: reason, Notes: []string{reason}}}
}

func powerModelForProduct(key usbID, product string) (powerModel, bool) {
	m, ok := powerModels[key]
	if !ok {
		return m, false
	}
	product = strings.TrimSpace(cleanLogitechText(product))
	upper := strings.ToUpper(product)
	switch m.protocol {
	case thunderMiniPower:
		return m, thunderMiniName(product)
	case atkKeyboard:
		// Evision 设备共享 PID，只有已知产品名才查询。VGN 用 06 子命令。
		const suffix = " 2.4G DONGLE"
		if strings.HasSuffix(upper, suffix) == m.wired {
			return m, false
		}
		model := strings.TrimSuffix(upper, suffix)
		switch model {
		case "ATK V75X":
		case "VXE V75X":
			m.vendor, m.name = "vxe", model
		case "VGN S99", "VGN V98PRO V2", "VGN V98 PRO", "VGN V98PRO", "VGN N75 PRO", "VGN VXE75 V2", "VGN VXE75":
			m.vendor, m.name, m.protocol = "vgn", model, vgnEvision
		case "VXE V87", "VXE V87 RGB":
			m.vendor, m.name, m.protocol = "vxe", model, vgnEvision
		default:
			return m, false
		}
	case glwPower:
		if key.pid == 0x3033 {
			switch strings.TrimSuffix(upper, " 2.4G") {
			case "MCHOSE G75 V2", "MCHOSE G87 V2", "MCHOSE K99 V3":
				m.name = strings.TrimSuffix(upper, " 2.4G")
			default:
				return m, false // K87S 也使用 3033，但协议不同
			}
		}
	case sonixPower, aulaHubPower, compxKeyboard:
		if strings.Contains(upper, "MOUSE") || strings.Contains(upper, "鼠标") {
			return m, false
		}
		if m.vendor == "generic" || m.vendor == "mchose" {
			switch {
			case thunderBrand(upper):
				m.vendor = "thunderobot"
			case strings.Contains(upper, "AULA"), strings.Contains(upper, "狼蛛"):
				m.vendor = "aula"
			case strings.Contains(upper, "AJAZZ"), strings.Contains(upper, "黑爵"):
				m.vendor = "ajazz"
			case strings.Contains(upper, "MCHOSE"):
				m.vendor = "mchose"
			case strings.Contains(upper, "REDRAGON"):
				m.vendor = "redragon"
			}
			if m.vendor != "generic" && product != "" {
				m.name = product
			}
		}
	}
	return m, true
}

var powerSequence atomic.Uint32

func sumPower(b []byte) (sum byte) {
	for _, v := range b {
		sum += v
	}
	return
}

func powerRequest(p powerProtocol, pid uint16, report byte) []byte {
	switch p {
	case nearlinkInfo:
		return []byte{11, 0x13, 0, 0}
	case thunderMiniPower:
		return []byte{3, 0x87, 0, 0, 1, 0, 2, 0}
	case nuphyIOPower:
		return []byte{0, 0x55, 5, 0, 0x21, 1, 0x20, 0, 0}
	case sonixPower:
		q := make([]byte, 33)
		q[1], q[2], q[32] = 0x20, 1, 0x21
		return q
	case aulaHubPower:
		return []byte{0, 0xaa, 0x10}
	case compxKeyboard:
		q := make([]byte, 20)
		q[0], q[1], q[19] = 0x13, 0x4a, 0x5d
		return q
	case rainy75Power:
		return []byte{0, 0xbe, 0xbb, 4, 0xed}
	case vgnBeiying:
		q := make([]byte, 20)
		q[0], q[1], q[2] = 0x13, 0x4a, 1
		q[19] = sumPower(q[:19])
		return q
	case atkKeyboard, vgnEvision:
		seq := powerSequence.Add(1)
		q := []byte{4, byte(seq), byte(seq >> 8), 0x1a}
		if p == vgnEvision {
			q = append(q, 6)
		}
		return q
	case glwPower:
		return []byte{0, 0x55, 5, 0, 56, 56}
	case akkoPower:
		if pid == 0x0024 {
			return []byte{4, 0, 0, 0x1a, 6}
		}
		return []byte{4, 0x72, 0, 0x1a, 3, 0, 0, 0x55}
	case rogKeyboard:
		return []byte{report, 0x12, 1}
	case rogMouse:
		return []byte{report, 0x12, 7}
	case omniPairs:
		return []byte{1, 0xa0, 0, 0}
	case keychronRaw:
		if pid == 0x1260 {
			return []byte{0, 0xa7, 0x31}
		}
		return []byte{0, 0xa4}
	case keychronMouse:
		return []byte{0x51, 6}
	case ikbcPower:
		return []byte{6}
	case apexPower:
		return []byte{0}
	case dareuPower:
		return []byte{0x0a, 0, 4, 7, 0x80}
	}
	return nil
}

// 在匹配命令、校验和及有效范围前，不能把回显、休眠和其他报告解释为电量。
func parsePower(p powerProtocol, pid uint16, q, b []byte) (reading, error) {
	if len(q) == 0 || len(b) < 3 || b[0] != q[0] {
		return reading{}, errFrame
	}
	var r reading
	var level byte
	switch p {
	case nearlinkInfo:
		if len(b) != 64 || b[0] != 11 || b[1] != 0x13 || b[3] != 0 || b[4] > 7 || b[17] > 1 || b[20] > 1 {
			return r, errFrame
		}
		level = b[18]
		r.ChargeKnown, r.Charging = true, b[20] == 0 && level < 100 && b[17] == 1
	case thunderMiniPower:
		if len(b) != 64 || len(q) != 8 || !bytes.Equal(b[:8], q) {
			return r, errFrame
		}
		level = b[8]
	case nuphyIOPower:
		if len(b) != 65 || !bytes.Equal(b[1:4], []byte{0xaa, 5, 0}) || !bytes.Equal(b[5:9], []byte{1, 0x20, 0, 0}) || sumPower(b[5:]) != b[4] {
			return r, errFrame
		}
		level, r.ChargeKnown, r.Charging = b[9]&127, true, b[9]&128 != 0
	case sonixPower:
		if len(b) != 33 || !bytes.Equal(b[:4], []byte{0, 0x20, 1, 0}) || bytes.Equal(q, b) {
			return r, errFrame
		}
		level = b[4]
	case aulaHubPower:
		if len(b) != 33 || b[1] != 0x55 || b[2] != 0x10 {
			return r, errFrame
		}
		level = b[26]
	case compxKeyboard:
		if len(b) != 20 || b[1]&0x7f != 0x4a {
			return r, errFrame
		}
		withoutSum := (pid == 0x2001 || pid == 0x2004) && b[19] == 0 && b[2] == 1 && b[3] == 0
		if !withoutSum && sumPower(b[:19]) != b[19] {
			return r, errFrame
		}
		level, r.ChargeKnown, r.Charging = b[5], true, b[6]>>4 == 1
	case rainy75Power:
		if len(b) != 257 || b[1] != 0xbe || b[2] != 0xbb || (b[3] != 6 && b[3] != 10 && b[3] != 14) || b[b[3]] != 0xed || b[5] > 2 {
			return r, errFrame
		}
		level, r.ChargeKnown, r.Charging = b[4], true, b[5] == 2
	case vgnBeiying:
		if len(b) != 20 || b[1] != 0x4a || bytes.Equal(q, b) {
			return r, errFrame
		}
		level = b[5]
	case atkKeyboard, vgnEvision:
		if (len(b) != 32 && len(b) != 64) || len(q) < 4 || !bytes.Equal(q[:4], b[:4]) || b[5] != 0 || b[6] != 0 || b[9] > 2 {
			return r, errFrame
		}
		level, r.ChargeKnown, r.Charging = b[8], true, b[9] != 0
	case glwPower:
		if len(b) != 65 || b[1] != 0xaa || b[2] != 5 || b[3] != 0 || b[5] != 56 || b[6] != 0 || b[7] != 0 || b[4] != sumPower(b[5:]) {
			return r, errFrame
		}
		level, r.ChargeKnown, r.Charging = b[41]&127, true, b[41]&128 != 0
	case akkoPower:
		if len(b) != 64 || b[3] != 0x1a {
			return r, errFrame
		}
		level, r.ChargeKnown, r.Charging = b[8], true, b[9] != 0
	case rogKeyboard, rogMouse:
		if b[1] == 0xff && b[2] == 0xaa {
			return r, errAsleep
		}
		if len(b) < 12 || !bytes.Equal(b[:3], q) {
			return r, errFrame
		}
		r.ChargeKnown = true
		if p == rogKeyboard {
			level, r.Charging = b[6], b[9] == 1
			switch pid {
			case 0x1b06, 0x1b04, 0x193c, 0x193e:
				level = b[11]
			}
		} else {
			level, r.Charging = b[5], b[10] != 0
			switch pid {
			case 0x18e3, 0x18e5, 0x195e, 0x1960, 0x1a57, 0x1a59, 0x1906, 0x1908, 0x1947, 0x1949:
				if level > 4 {
					return r, errFrame
				}
				level *= 25
			}
		}
	case keychronRaw:
		if len(b) != 33 || !bytes.HasPrefix(b, q) {
			return r, errFrame
		}
		r.ChargeKnown = true
		if pid == 0x1260 {
			level, r.Charging = b[3], b[4] != 0
		} else {
			if b[5] > 2 {
				return r, errFrame
			}
			level, r.Charging = b[2], b[5] == 1
			if b[5] == 2 {
				r.ChargeText = "已充满"
			}
		}
	case keychronMouse:
		if len(b) < 13 || b[1] != 6 || b[2] != 1 || binary.LittleEndian.Uint16(b[4:]) != 0x3434 ||
			keychronMice[binary.LittleEndian.Uint16(b[6:])] == "" || b[12] > 1 {
			return r, errFrame
		}
		level, r.ChargeKnown, r.Charging = b[11], true, b[12] == 1
	case ikbcPower:
		if len(b) != 8 || !bytes.Equal(b[1:7], make([]byte, 6)) {
			return r, errFrame
		}
		level = b[7]
	case apexPower:
		if b[1] != 0x12 || b[2]&127 < 1 || b[2]&127 > 21 {
			return r, errFrame
		}
		return reading{Percent: int((b[2]&127)-1) * 5, ChargeKnown: true, Charging: b[2]&128 != 0}, nil
	case dareuPower:
		if len(b) != 65 || b[1]&15 != 2 || b[3] != 7 || b[4] != 0x80 || b[7] > 1 {
			return r, errFrame
		}
		maxLevel := int(b[9])
		if maxLevel == 0 {
			maxLevel = 100
		}
		if int(b[8]) > maxLevel {
			return r, errFrame
		}
		level, r.ChargeKnown, r.Charging = byte(int(b[8])*100/maxLevel), true, b[7] == 1
	default:
		return r, errUnsupported
	}
	if level > 100 {
		return reading{}, errFrame
	}
	if level == 0 && !r.Charging && p != nuphyIOPower {
		return reading{}, errAsleep
	}
	r.Percent = int(level)
	return r, nil
}

// OMNI 每类只有一个报告通道，不能把同一份电量分配给两台同类配对设备。
func omniDevices(b []byte) (map[powerProtocol]uint16, error) {
	if len(b) != 64 || b[0] != 1 || b[1] != 0xa0 || b[2] != 0 {
		return nil, errFrame
	}
	count := int(binary.LittleEndian.Uint16(b[3:5]))
	if count > (len(b)-5)/4 {
		return nil, errFrame
	}
	ids := map[powerProtocol]uint16{}
	for i := 5; i < 5+4*count; i += 4 {
		pid := binary.LittleEndian.Uint16(b[i:])
		if pid == 0 {
			return nil, errFrame
		}
		var p powerProtocol
		switch {
		case omniKeyboards[pid] != "":
			p = rogKeyboard
		case omniMice[pid] != "":
			p = rogMouse
		default:
			continue
		}
		if ids[p] != 0 {
			return nil, errFrame
		}
		ids[p] = pid
	}
	return ids, nil
}
func keychronSlot(b []byte) (uint16, error) {
	if len(b) != 33 || b[0] != 0 || b[1] != 0xb2 || int(b[2]) > 6 {
		return 0, errFrame
	}
	var id uint16
	for i := 0; i < int(b[2]); i++ {
		slot := b[3+i*5:][:5]
		if binary.LittleEndian.Uint16(slot) != 0x3434 || slot[4] != 1 {
			continue
		}
		pid := binary.LittleEndian.Uint16(slot[2:])
		if pid == 0x1260 || (pid >= 0x0a50 && pid <= 0x0a58) {
			if id != 0 {
				return 0, errFrame
			}
			id = pid
		}
	}
	if id == 0 {
		return 0, errAsleep
	}
	return id, nil
}
func dareuSlot(b []byte) (byte, error) {
	if len(b) != 65 || b[0] != 10 || b[1]&15 != 2 || b[3] != 0 || b[4] != 0xa0 || b[7] > 5 {
		return 0, errFrame
	}
	var n byte
	for i := byte(0); i < b[7]; i++ {
		if b[8+3*i] != 0 {
			if n != 0 {
				return 0, errFrame
			}
			n = i + 1
		}
	}
	if n == 0 {
		return 0, errAsleep
	}
	return n, nil
}

func readPowerChannel(id string, key usbID, m powerModel, report byte, paired uint16, read reportReader) (device, error) {
	pid := key.pid
	conn := "无线接收器"
	if m.wired {
		conn = "有线"
	}
	if paired != 0 {
		pid = paired
		conn = "ROG OMNI 接收器"
	}
	if m.protocol == keychronRaw && !m.wired {
		b, e := read([]byte{0, 0xb2}, func(b []byte) bool { return len(b) == 33 && b[1] == 0xb2 })
		if e != nil {
			return device{}, e
		}
		pid, e = keychronSlot(b)
		if e != nil {
			return device{}, e
		}
		if pid == 0x1260 {
			m.name = "Keychron Q6 Ultra 8K"
		} else {
			m.name = "Keychron K5 Max"
		}
		paired = pid
	}
	q := powerRequest(m.protocol, pid, report)
	if m.protocol == dareuPower && !m.wired {
		b, e := read([]byte{10, 0, 6, 0, 0xa0}, func(b []byte) bool { _, err := dareuSlot(b); return err == nil })
		if e != nil {
			return device{}, e
		}
		slot, e := dareuSlot(b)
		if e != nil {
			return device{}, e
		}
		q[1] = slot << 4
	}
	b, e := read(q, func(b []byte) bool { _, err := parsePower(m.protocol, pid, q, b); return err == nil })
	if e != nil {
		return device{}, e
	}
	r, e := parsePower(m.protocol, pid, q, b)
	if e != nil {
		return device{}, e
	}
	if m.protocol == keychronMouse {
		paired = binary.LittleEndian.Uint16(b[6:])
		m.name = "Keychron " + keychronMice[paired]
	}
	note := "实验性电量监测，未开放板载参数写入。"
	if m.protocol == ikbcPower {
		note = "接收器缓存电量，更换电池后可能需要重新插拔接收器。"
	}
	if paired != 0 {
		id += fmt.Sprintf("#paired=%04x", paired)
		note += fmt.Sprintf(" 配对 PID %04X。", paired)
	}
	return powerDevice(id, key, m, conn, r, note), nil
}
