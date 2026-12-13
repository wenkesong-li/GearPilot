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

func powerModelForProduct(key usbID, product string) (powerModel, bool) {
	m, ok := powerModels[key]
	if !ok {
		return m, false
	}
	product = strings.TrimSpace(cleanLogitechText(product))
	upper := strings.ToUpper(product)
	switch m.protocol {
	case atkKeyboard:
		switch {
		case key.pid == 0x5055 && upper == "ATK V75X":
		case key.pid == 0x5088 && upper == "ATK V75X 2.4G DONGLE":
		case key.pid == 0x5088 && upper == "VGN N75 PRO 2.4G DONGLE":
			m.vendor, m.name = "vgn", "VGN N75 Pro"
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
	case atkKeyboard:
		seq := powerSequence.Add(1)
		return []byte{4, byte(seq), byte(seq >> 8), 0x1a}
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
	case sonixPower:
		if len(b) != 33 || !bytes.Equal(b[:4], []byte{0, 0x20, 1, 0}) {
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
	case atkKeyboard:
		if len(b) != 32 || len(q) != 4 || !bytes.Equal(q, b[:4]) || b[5] != 0 || b[6] != 0 || b[9] > 2 {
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
	if level == 0 && !r.Charging {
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
