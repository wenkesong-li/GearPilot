package main

import "strings"

// 雷神 Web 驱动 X7s、MLX 的 Config/env-models.json。这里只用于显示，不能授权写入。
var thunderMice = map[usbID]struct {
	model    string
	wireless bool
}{
	{0x3973, 0x0206}: {"X7s Pro Ultra", false}, {0x3973, 0x0207}: {"X7s Pro Ultra", true},
	{0x3973, 0x0214}: {"X7s Pro Ultra", false}, {0x3973, 0x0215}: {"X7s Pro Ultra", true},
	{0x3973, 0x0208}: {"X7s", false}, {0x3973, 0x0209}: {"X7s", true},
	{0x3973, 0x0210}: {"X7s Pro", false}, {0x3973, 0x0211}: {"X7s Pro", true},
	{0x373e, 0x0053}: {"MLX 凌", false}, {0x373e, 0x0052}: {"MLX 凌", true},
	{0x373e, 0x007a}: {"ML9 Air", false},
}

func thunderBrand(s string) bool {
	n := strings.ToUpper(strings.TrimSpace(s))
	return strings.Contains(n, "THUNDEROBOT") || strings.Contains(n, "THUNDERROBOT") || strings.Contains(n, "雷神")
}

func thunderMiniName(s string) bool {
	n := strings.NewReplacer(" ", "", "_", "", "-", "").Replace(strings.ToUpper(s))
	return strings.Contains(n, "ML9MINI8K") || (thunderBrand(n) && strings.Contains(n, "ML9") && !strings.Contains(n, "AIR"))
}

// ML6PRO/cfg.json 的 PID 在其他品牌上也有使用。不以共享编号猜测品牌或控制能力。
func thunderML6(key usbID, product, manufacturer string) (usbMouseProfile, bool) {
	if key.vid != 0x3554 {
		return usbMouseProfile{}, false
	}
	switch key.pid {
	case 0xf5d5, 0xf54f, 0xf55e, 0xf54d, 0xf511:
	default:
		return usbMouseProfile{}, false
	}
	n := strings.ReplaceAll(strings.ToUpper(product), " ", "")
	if !strings.Contains(n, "ML6PRO") && !thunderBrand(product) && !thunderBrand(manufacturer) {
		return usbMouseProfile{}, false
	}
	if strings.Contains(n, "KEYBOARD") || strings.Contains(n, "键盘") {
		return usbMouseProfile{}, false
	}
	return usbMouseProfile{"thunderobot", "ThundeRobot ML6 Pro", compX, key.pid == 0xf5d5 || key.pid == 0xf54f}, true
}

func thunderIdentity(key usbID, product, manufacturer string, usage uint16) (device, bool) {
	if usage != 2 && usage != 6 {
		return device{}, false
	}
	name := cleanLogitechText(product)
	n := strings.ToUpper(name)
	for _, exclude := range []string{"BOOTLOADER", "HEADSET", "GAMEPAD", "MOUSEPAD", "耳机", "手柄", "鼠标垫"} {
		if strings.Contains(n, exclude) {
			return device{}, false
		}
	}
	kind, conn := "鼠标", "USB"
	if usage == 6 {
		kind = "键盘"
	}
	if m, ok := thunderMice[key]; ok {
		if usage != 2 || strings.Contains(n, "KEYBOARD") {
			return device{}, false
		}
		name = "ThundeRobot " + m.model
		conn = "有线"
		if m.wireless {
			conn = "无线接收器"
		}
	} else if key == (usbID{0x372e, 0x105b}) && strings.Contains(strings.ReplaceAll(n, " ", ""), "VIC68SE") {
		if usage != 6 {
			return device{}, false
		}
		conn = "有线"
	} else {
		if !thunderBrand(name) && !thunderBrand(manufacturer) {
			return device{}, false
		}
		kbd := strings.Contains(n, "KEYBOARD") || strings.Contains(n, "键盘") || strings.Contains(n, "VIC")
		mouse := strings.Contains(n, "MOUSE") || strings.Contains(n, "鼠标") || strings.Contains(n, "ML")
		if (kbd && usage != 6) || (mouse && usage != 2) {
			return device{}, false
		}
		if name == "" {
			name = "ThundeRobot " + kind
		}
	}
	reason := "已识别设备，当前 USB 接口尚未适配电量及设置。"
	return device{Vendor: "thunderobot", VID: key.vid, PID: key.pid, Info: modelInfo{Name: name, Kind: kind, Connection: conn},
		Caps: &mouseFeatures{DPIReadOnly: true, RateReadOnly: true, BatteryReason: reason, DPIReason: reason, RateReason: reason, Notes: []string{reason}}}, true
}
