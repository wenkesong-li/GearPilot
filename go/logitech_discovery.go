package main

import "fmt"

type logitechHIDCandidate struct {
	path string
	spec hidppCollectionSpec
}
type logitechHIDGroup struct {
	id, name, connection              string
	pid                               uint16
	mouse, keyboard, includeKeyboards bool
	candidates                        []logitechHIDCandidate
	accessError                       error
}

func logitechIdentification(g *logitechHIDGroup, id, name, reason string) device {
	caps := mouseFeatures{BatteryReason: reason, DPIReason: reason, RateReason: reason, Notes: []string{reason}}
	kind := "鼠标"
	if _, ok := logitechReceiver(g.pid); ok && id == g.id {
		kind = "接收器"
	} else if id == g.id && g.keyboard && !g.mouse {
		kind = "键盘"
	}
	if name == "" {
		name = fmt.Sprintf("Logitech %s（PID %04X）", kind, g.pid)
	}
	return device{ID: id, VID: 0x046d, PID: g.pid, Info: modelInfo{Name: name, Kind: kind, Connection: g.connection}, Caps: &caps}
}

func probeLogitechGroup(g *logitechHIDGroup, receiver receiverInfo, isReceiver bool, t hidppTransport) []device {
	var devices []device
	addresses := []byte{0xff}
	if g.pid == 0xc088 && !isReceiver {
		addresses = []byte{1}
	} else if !isReceiver && logitechWiredNames[g.pid] != "" {
		addresses = []byte{0xff, 1}
	}
	if isReceiver {
		addresses = nil
		for slot := byte(1); slot <= receiver.Slots; slot++ {
			addresses = append(addresses, slot)
		}
	}
	before := len(devices)
	var lastErr error
	for _, address := range addresses {
		var pairing logitechPairing
		fastSlot := address == 1 && (g.pid == 0xc54d || g.pid == 0xc54f)
		if isReceiver && !fastSlot {
			var pairErr error
			pairing, pairErr = readLogitechPairing(t, address, receiver.Family)
			if pairErr == nil && !pairing.Paired {
				continue
			}
			if pairErr != nil {
				lastErr = pairErr
			}
		}
		keyboardHint := pairing.Kind == "键盘" || (!isReceiver && g.keyboard && !g.mouse && logitechWiredNames[g.pid] == "")
		if keyboardHint && !g.includeKeyboards {
			continue
		}
		m, probeErr := probeLogitechEndpoint(t, g.pid, address, keyboardHint)
		id := g.id
		if isReceiver {
			id += fmt.Sprintf("#slot=%d", address)
		}
		if probeErr != nil {
			lastErr = probeErr
			if fastSlot && g.pid == 0xc54d {
				pairing, _ = readLogitechPairing(t, address, receiver.Family)
			}
			if pairing.Paired && (pairing.Kind == "鼠标" || pairing.Kind == "轨迹球" || (g.includeKeyboards && pairing.Kind == "键盘")) {
				if pairing.Identity != "" {
					id += "#id=" + pairing.Identity
				}
				name := pairing.Name
				if name == "" {
					name = fmt.Sprintf("Logitech %s（槽位 %d）", pairing.Kind, address)
				}
				d := logitechIdentification(g, id, name, pairing.Kind+"当前不应答："+probeErr.Error())
				d.Info.Kind = pairing.Kind
				devices = append(devices, d)
			}
			continue
		}
		if isReceiver {
			if !m.kindKnown && len(m.xRanges) > 0 {
				m.SetReceiverIdentity("", "鼠标", "")
			}
			m.SetReceiverIdentity(pairing.Name, pairing.Kind, pairing.Identity)
		} else {
			m.SetDirectConnection()
		}
		if !isReceiver {
			kind := "鼠标"
			if keyboardHint {
				kind = "键盘"
			}
			m.SetReceiverIdentity(g.name, kind, "")
		}
		if !m.IsMouse && !(g.includeKeyboards && m.Kind == "键盘") {
			continue
		}
		if !isReceiver && address == 0xff && len(addresses) > 1 && m.dpiIndex == 0 && !m.features.Battery {
			continue
		}
		if m.Identity != "" {
			id += "#id=" + m.Identity
		}
		name := m.Name
		if m.IsMouse {
			name = m.gamingName(g.pid, pairing.WPID)
			if name == logitechWiredNames[0xc094] || name == logitechWiredNames[0xc09b] {
				m.prepareGPWControl()
			}
			if name == logitechWiredNames[0xc0a8] {
				m.prepareGPW5()
			}
		} else if name == "" || name == "Logitech HID++ 设备" {
			name = "Logitech HID++ 键盘"
		}
		if name == "" {
			name = g.name
		}
		devices = append(devices, device{ID: id, VID: 0x046d, PID: g.pid, Info: modelInfo{Name: name, Kind: m.Kind, Connection: g.connection}, Backend: m})
		if !isReceiver || (fastSlot && receiver.MaxDevices == 1) {
			break
		}
	}
	// 后端共享同一物理HID连接，所有读数完成后由幂等Close统一回收。
	retained := false
	for _, d := range devices[before:] {
		if d.Backend != nil {
			retained = true
			break
		}
	}
	if !retained {
		t.Close()
	}
	if len(devices) == before {
		reason := "未发现在线且可识别的鼠标"
		if g.includeKeyboards {
			reason = "未发现在线且可识别的键鼠"
		}
		if lastErr != nil {
			reason += "：" + lastErr.Error()
		}
		devices = append(devices, logitechIdentification(g, g.id, g.name, reason))
	}
	return devices
}
