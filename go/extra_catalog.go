package main

import "strings"

type usbID struct{ vid, pid uint16 }
type mouseProtocol byte

const (
	nameOnly mouseProtocol = iota
	mchoseClassic
	mchoseA5
	mchoseG3
	mchoseV3Info
	compX
	compXF2
	compXSplit
	vgnKC2
	vgnDragonfly
	vgnExtreme
	vgnKing
	atkNano
	lamzuAurora
)

type usbMouseProfile struct {
	vendor, name string
	protocol     mouseProtocol
	receiver     bool
}

// VID/PID 只选查询协议。共用接收器的名称须以设备回复或 USB 产品名称为准。
var classicModels = map[usbID]struct {
	name   string
	maxDPI int
}{
	{0x5253, 0x0010}: {"A7 Pro", 26000},
	{0x5253, 0x0011}: {"A7 Ultra", 42000},
	{0x5253, 0x1011}: {"A7 Ultra", 42000},
	{0x5253, 0x00b0}: {"L7 Pro", 26000},
	{0x5253, 0x00b1}: {"L7 Ultra", 42000},
	{0x5253, 0x0031}: {"M7 Ultra", 42000},
	{0x3837, 0x4015}: {"L7 Pro+", 26000},
	{0x3837, 0x4018}: {"A7 V2 Pro", 26000},
	{0x3837, 0x4019}: {"A7 V2 Ultra", 42000},
	{0x3837, 0x4021}: {"A7 V2 Ultra+", 42000},
	{0x3837, 0x4023}: {"A7 V2 Pro+", 26000},
	{0x3837, 0x4150}: {"K7 Ultra", 42000},
}

var extraMice = buildMouseProfiles()

func buildMouseProfiles() map[usbID]usbMouseProfile {
	profiles := make(map[usbID]usbMouseProfile)
	add := func(protocol mouseProtocol, name string, vid, cable, receiver uint16) {
		vendor, _, _ := strings.Cut(name, " ")
		for i, pid := range []uint16{cable, receiver} {
			if pid == 0 {
				continue
			}
			id := usbID{vid, pid}
			if _, ok := profiles[id]; ok {
				panic("重复的鼠标 USB 标识")
			}
			profiles[id] = usbMouseProfile{strings.ToLower(vendor), name, protocol, i == 1}
		}
	}
	for id, m := range classicModels {
		add(mchoseClassic, "MCHOSE "+m.name, id.vid, id.pid, 0)
	}
	for _, vid := range []uint16{0x5253, 0x3837} {
		for _, pid := range []uint16{0x100a, 0x100b, 0x1020} {
			add(mchoseClassic, "MCHOSE 共用无线接收器", vid, 0, pid)
		}
	}
	add(mchoseClassic, "MCHOSE A7 Pro 接收器", 0x5253, 0, 0x1021)
	add(mchoseClassic, "MCHOSE K7 Ultra 接收器", 0x3837, 0, 0x1001)
	add(mchoseClassic, "MCHOSE A5 V2 Ultra", 0x3837, 0, 0x100c)
	add(mchoseClassic, "MCHOSE A5 V2 Ultra", 0x41e4, 0x1101, 0x1102)
	add(mchoseClassic, "MCHOSE A7X Ultra", 0x3837, 0, 0x1009)
	add(mchoseClassic, "MCHOSE 鼠标", 0x3837, 0x4022, 0)
	add(mchoseClassic, "MCHOSE A5 Ultra / G3 Ultra 4K / 8K", 0x0bda, 0x4762, 0)
	add(mchoseA5, "MCHOSE A5 Pro", 0x2023, 0xf017, 0)
	add(mchoseA5, "MCHOSE A5 Pro Max", 0x2023, 0xf019, 0xf018)
	for _, pid := range []uint16{0xf013, 0xf015} {
		add(mchoseA5, "MCHOSE A5 Pro / Pro Max", 0x2023, 0, pid)
	}
	add(mchoseG3, "MCHOSE G3 V2", 0x3837, 0x418c, 0x4245)
	add(mchoseG3, "MCHOSE G7", 0xa8a5, 0, 0x2255)
	add(mchoseV3Info, "MCHOSE V3 鼠标接收器", 0x3837, 0, 0x101c)
	add(mchoseV3Info, "MCHOSE V7 Pro", 0x3837, 0, 0x101d)
	for _, pid := range []uint16{0x403a, 0x403b, 0x403d, 0x403e, 0x4041} {
		add(mchoseV3Info, "MCHOSE V3 鼠标", 0x3837, pid, 0)
	}

	add(compXSplit, "VGN 蜻蜓 F1", 0x25a7, 0, 0xfa7c)
	add(compX, "VGN 蜻蜓 F1 Pro", 0x3554, 0xf502, 0xf503)
	add(compX, "VGN 蜻蜓 F1 MOBA / Pro Max", 0x3554, 0xf506, 0xf505)
	add(compX, "VGN 蜻蜓 F1S", 0x3554, 0xf50a, 0)
	add(compX, "VGN 蜻蜓 F2 Pro Max", 0x3554, 0xfb3d, 0xfb3e)
	add(compX, "VGN 蜻蜓 F2 Master GT", 0x391d, 0x1032, 0x102d)
	add(compXF2, "VGN 蜻蜓 F2 Master+", 0x3554, 0xfb57, 0xfb56)
	add(vgnDragonfly, "VGN 蜻蜓 3 SE", 0x391d, 0, 0x1a01)
	add(vgnDragonfly, "VGN 蜻蜓 3 Pro", 0x391d, 0, 0x1a03)
	for _, pid := range []uint16{0x1a09, 0x1a0a, 0x1a14, 0x1a16} {
		add(vgnDragonfly, "VGN 无线鼠标", 0x391d, 0, pid)
	}
	add(vgnExtreme, "VGN 蜻蜓 F1 V2 Extreme", 0x391d, 0x101b, 0x1a18)
	add(vgnExtreme, "VGN Falcon 3 Extreme", 0x391d, 0x102e, 0x1a2a)
	add(vgnExtreme, "VGN Falcon 3 Extreme+", 0x391d, 0x1037, 0x1a29)
	add(vgnKing, "VGN 蜻蜓 King", 0x372e, 0x10ac, 0x10ad)
	add(vgnKing, "VGN 蜻蜓 King", 0x9981, 0x6002, 0x7002)
	add(vgnKC2, "VGN 蜻蜓 3 Turbo", 0x391d, 0x1023, 0x1a20)
	add(vgnKC2, "VGN 蜻蜓 3 Turbo+", 0x391d, 0x1024, 0x1a21)
	add(vgnKC2, "VGN 蜻蜓 3 MINI Turbo", 0x391d, 0x103c, 0x1a35)
	add(vgnKC2, "VGN 蜻蜓 3 MINI Turbo+", 0x391d, 0x103d, 0x1a36)
	add(vgnKC2, "VGN 蜻蜓 3 RT+", 0x391d, 0x1045, 0x1a3e)
	add(vgnKC2, "VGN 蜻蜓 F1 V5 Turbo", 0x391d, 0x1025, 0x1a22)
	add(vgnKC2, "VGN 蜻蜓 F1 V5 Turbo+", 0x391d, 0x1026, 0x1a23)
	add(vgnKC2, "VGN 蜻蜓 F1 V5 Air Turbo", 0x391d, 0x1042, 0x1a3b)
	add(vgnKC2, "VGN 蜻蜓 F1 V5 Air Turbo+", 0x391d, 0x1043, 0x1a3c)
	add(compX, "VXE R1 Pro / Pro Max", 0x3554, 0xf58c, 0xf58a)
	add(compX, "VXE R1 / SE / SE+", 0x3554, 0xf58f, 0xf58e)
	add(compX, "VXE R1 SE+", 0x373b, 0, 0x1085)
	add(compX, "VXE R1 SE", 0x373b, 0, 0x10c9)
	add(compX, "VXE MAD R", 0x373b, 0x103f, 0x104d)
	add(compX, "VXE MAD R Major Plus", 0x373b, 0x104c, 0x1040)
	add(compX, "ATK F1 Ultimate", 0x373b, 0x102e, 0x1031)
	add(compX, "ATK A9 Ultimate", 0x373b, 0x11b6, 0x11d9)
	add(compX, "ATK 共用 8K 接收器", 0x373b, 0, 0x1278)
	add(compX, "ATK A9 Air 8K 接收器", 0x373b, 0, 0x1279)
	add(compX, a9AirPlusName, 0x373b, 0x127f, 0)
	add(compX, a9AirPlusName, 0x373b, 0x1293, 0)
	add(atkNano, a9AirPlusName, 0x373b, 0x1288, 0)
	add(compX, "ATK X1 Pro", 0x373b, 0, 0x1088)
	add(compX, "ATK X1 Pro Max", 0x373b, 0, 0x1089)
	add(compX, "ATK F1 Pro Max", 0x373b, 0, 0x1086)
	add(compX, "ATK F1 Ultimate", 0x373b, 0, 0x1087)
	add(atkNano, "ATK X1 V2", 0x373b, 0, 0x12e9)
	for _, pid := range []uint16{0x1216, 0x1263, 0x1264, 0x12dc, 0x133f} {
		add(atkNano, "ATK NANO 接收器", 0x373b, 0, pid)
	}
	for pid, name := range loadATKPowerNames() {
		add(compX, name, 0x373b, pid, 0)
	}
	add(compX, "VGN 蜻蜓 F2 Ultra+", 0x3554, 0, 0xfb49)
	add(compX, "ATK 共用 8K 接收器", 0x373b, 0, 0x101b)
	add(compX, "ATK 共用 8K 接收器", 0x373b, 0, 0x111a)
	add(compX, "ATK 共用 8K NANO 接收器", 0x373b, 0, 0x11fe)
	for key, model := range lamzuMice {
		if model.protocol == compXSplit {
			continue // Shared 25A7 IDs require the HID product string.
		}
		if _, exists := profiles[key]; exists {
			panic("重复的鼠标 USB 标识")
		}
		profiles[key] = model
	}
	return profiles
}
