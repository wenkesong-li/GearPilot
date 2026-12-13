package main

// 协议依据及限制见 docs/COMPATIBILITY.md。这里的 USB 标识只筛选候选接口，
// 还要核对实际描述符、报告 ID、必要的产品名以及应答。多品牌共用的 PID 不指定某一家。
type powerProtocol uint8

const (
	sonixPower powerProtocol = iota + 1
	aulaHubPower
	compxKeyboard
	atkKeyboard
	akkoPower
	rogKeyboard
	rogMouse
	omniPairs
	keychronRaw
	keychronMouse
	ikbcPower
	apexPower
	glwPower
	dareuPower
	nuphyIOPower
	thunderMiniPower
	nearlinkInfo
	vgnEvision
	vgnBeiying
	rainy75Power
)

type powerModel struct {
	vendor, name, kind string
	protocol           powerProtocol
	wired              bool
}

func powerKeyboard(vendor, name string, p powerProtocol) powerModel {
	return powerModel{vendor, name, "键盘", p, false}
}
func powerMouse(vendor, name string, p powerProtocol) powerModel {
	return powerModel{vendor, name, "鼠标", p, false}
}

var powerModels = func() map[usbID]powerModel {
	m := map[usbID]powerModel{
		{0x372e, 0x101b}: powerMouse("thunderobot", "ThundeRobot ML9 Mini 8K", thunderMiniPower),
		{0x372e, 0x101c}: {"thunderobot", "ThundeRobot ML9 Mini 8K", "鼠标", thunderMiniPower, true},
	}
	for key, name := range map[usbID]string{
		{0x258a, 0x024f}: "VGN V98 Pro V3", {0x258a, 0x027f}: "VGN V98 Pro V3",
		{0x258a, 0x027b}: "VGN V87 V2", {0x391d, 0x2a01}: "VGN N75 V2", {0x391d, 0x2a02}: "VGN V108",
	} {
		m[key] = powerKeyboard("vgn", name, vgnBeiying)
	}
	m[usbID{0x36b0, 0x3071}] = powerKeyboard("wobkey", "WOBKEY Rainy75 V2", rainy75Power)
	m[usbID{0x36b0, 0x3075}] = powerModel{"wobkey", "WOBKEY Rainy75 V2", "键盘", rainy75Power, true}
	// ML8 网页驱动中的 FF A0:0002 鼠标信息通道。只查询 13h，不写设置。
	for pid, model := range map[uint16]string{
		0xff50: "ThundeRobot ML8", 0xff52: "ThundeRobot ML8 4K", 0xff56: "ThundeRobot ML8 4K", 0xff80: "ThundeRobot ML6 Lite",
		0xff14: "VXE G2 3311 NearLink", 0xff16: "VXE G1 NearLink", 0xff18: "VXE R1 Ultra", 0xff1a: "VXE R1 Ultra", 0xff1c: "VXE R1 Ultra",
	} {
		vendor := "thunderobot"
		if pid < 0xff50 {
			vendor = "vxe"
		}
		mouse := powerMouse(vendor, model, nearlinkInfo)
		m[usbID{0x363c, pid + 1}] = mouse
		mouse.wired = true
		m[usbID{0x363c, pid}] = mouse
	}
	// SONiX FF60:0061，输出 20 01。共享接收器仅在确实收到有效电量帧后显示。
	for _, k := range []struct {
		vid, pid      uint16
		vendor, model string
	}{
		{0x05ac, 0x024f, "generic", "SONiX 无线键盘"},
		{0x0c45, 0xfefe, "generic", "SONiX 无线键盘"},
		{0x0c45, 0xfdfd, "ajazz", "AJAZZ AK820 Pro"},
		{0x342d, 0xe479, "epomaker", "EPOMAKER P75"},
		{0x342d, 0xe489, "epomaker", "EPOMAKER Galaxy100"},
		{0x342d, 0xe471, "epomaker", "EPOMAKER TIDE 75"},
		{0x342d, 0xe485, "rk", "RK R75"},
		{0x342d, 0xe487, "rk", "RK 无线键盘"},
		{0x342d, 0xe51a, "generic", "NUT65"},
		{0x342d, 0xe49f, "generic", "Spade65"},
		{0x342d, 0xea80, "generic", "IO Custom 68"},
		{0x36b0, 0x30bd, "generic", "Essential75"},
		{0x36b0, 0x3005, "generic", "Linky87 / RS 8"},
		{0x55d4, 0x0664, "generic", "W-SOFLE"},
		{0xfffe, 0x0047, "generic", "Vortex NS75"},
		{0x362d, 0xd028, "generic", "SKN Qinglong"},
		{0x362d, 0xd030, "generic", "Lemokey Link 接收器"},
		{0x342d, 0xe4bc, "redragon", "Redragon K742B"},
		{0x342d, 0xe4c2, "monsgeek", "MonsGeek M1 V5 VIA"},
		{0x342d, 0xe4c5, "monsgeek", "MonsGeek M1 V5 VIA"},
		{0x342d, 0xe407, "weikav", "WEIKAV Lucky65 V2"},
		{0x342d, 0xe537, "weikav", "WEIKAV MAX102"},
		{0x388d, 0x0003, "lofree", "Lofree Flow2"},
		{0x0db0, 0x0ca0, "msi", "MSI FORGE TKL W"},
		{0x0db0, 0x8a8f, "msi", "MSI FORGE GK600 TKL"},
		{0x19f5, 0x3245, "nuphy", "NuPhy Air75 V2"},
		{0x19f5, 0x32f5, "nuphy", "NuPhy Halo75 V2"},
		{0x373b, 0x111f, "atk", "ATK A87 Pro"},
		{0x373b, 0x1151, "atk", "ATK A98 Pro"},
		{0x373b, 0x11ff, "atk", "ATK YOGO 75 Pro"},
		{0x36b0, 0x3122, "cidoo", "CIDOO QK104 Pro"},
		{0x36b0, 0x3035, "cidoo", "CIDOO QK61"},
		{0x6d66, 0x8888, "meletrix", "Meletrix Zoom75"},
		{0x6d66, 0x8572, "meletrix", "Meletrix Zoom64"},
	} {
		m[usbID{k.vid, k.pid}] = powerKeyboard(k.vendor, k.model, sonixPower)
	}
	m[usbID{0x0c45, 0xfefc}] = powerKeyboard("generic", "SONiX 无线键盘", aulaHubPower)
	m[usbID{0x19f5, 0xa011}] = powerModel{"nuphy", "NuPhy WH80", "键盘", nuphyIOPower, true}
	m[usbID{0x19f5, 0x8f01}] = powerKeyboard("nuphy", "NuPhy WH80", nuphyIOPower)
	m[usbID{0x19f5, 0x2620}] = powerKeyboard("nuphy", "NuPhy Kick75 IO", nuphyIOPower)
	for _, pid := range []uint16{0xfa09, 0xfb40} {
		m[usbID{0x3554, pid}] = powerKeyboard("generic", "CompX 无线键盘", compxKeyboard)
	}
	for _, pid := range []uint16{0x2001, 0x2004} {
		m[usbID{0x41e4, pid}] = powerKeyboard("mchose", "MCHOSE 无线键盘", compxKeyboard)
	}
	m[usbID{0x320f, 0x5088}] = powerKeyboard("atk", "ATK V75X", atkKeyboard)
	m[usbID{0x320f, 0x5055}] = powerModel{"atk", "ATK V75X", "键盘", atkKeyboard, true}
	m[usbID{0x1a81, 0x1202}] = powerKeyboard("ikbc", "iKBC W200 / W210", ikbcPower)
	m[usbID{0x3837, 0x3033}] = powerKeyboard("mchose", "MCHOSE 无线键盘", glwPower)
	m[usbID{0x3837, 0x300d}] = powerKeyboard("mchose", "MCHOSE Mix 87-III", glwPower)
	m[usbID{0x260d, 0x0042}] = powerKeyboard("dareu", "DAREU EK75 Pro", dareuPower)
	m[usbID{0x260d, 0x0046}] = powerModel{"dareu", "DAREU EK75 Pro", "键盘", dareuPower, true}
	m[usbID{0x260d, 0x1131}] = powerMouse("dareu", "DAREU A980 Pro", dareuPower)
	m[usbID{0x260d, 0x1148}] = powerModel{"dareu", "DAREU A980 Pro", "鼠标", dareuPower, true}
	m[usbID{0x1038, 0x1624}] = powerKeyboard("steelseries", "Apex Pro Mini Wireless", apexPower)
	m[usbID{0x1038, 0x1626}] = powerModel{"steelseries", "Apex Pro Mini Wireless", "键盘", apexPower, true}
	m[usbID{0x1038, 0x1630}] = powerKeyboard("steelseries", "Apex Pro TKL Wireless", apexPower)
	for pid, name := range map[uint16]string{0x0a50: "Keychron K5 Max", 0x1260: "Keychron Q6 Ultra 8K"} {
		m[usbID{0x3434, pid}] = powerModel{"keychron", name, "键盘", keychronRaw, true}
	}
	for _, pid := range []uint16{0xd028, 0xd030, 0xd031} {
		m[usbID{0x3434, pid}] = powerKeyboard("keychron", "Keychron Link", keychronRaw)
	}
	for pid, name := range map[uint16]string{0x000c: "Akko V9 Dash Pro", 0x000f: "Akko 8K", 0x0024: "Akko 8K", 0x0028: "Akko TAN8 Master"} {
		m[usbID{0x38ee, pid}] = powerMouse("akko", name, akkoPower)
	}
	m[usbID{0x0b05, 0x1ace}] = powerModel{vendor: "asus", name: "ROG OMNI", protocol: omniPairs}
	for pid, name := range map[uint16]string{
		0x1a83: "ROG Azoth", 0x1a85: "ROG Azoth", 0x1a07: "ROG Strix Scope RX TKL Wireless",
		0x193c: "ROG Falchion", 0x193e: "ROG Falchion", 0x1b04: "ROG Falchion RX",
		0x196b: "ROG Claymore II", 0x19f8: "ROG Strix Scope NX Wireless Deluxe",
	} {
		m[usbID{0x0b05, pid}] = powerModel{"asus", name, "键盘", rogKeyboard, pid == 0x1a83 || pid == 0x193c || pid == 0x1b04}
	}
	for _, a := range []struct {
		wired, receiver uint16
		name            string
	}{
		{0x1c69, 0, "ROG Harpe II Ace"}, {0x1b67, 0, "ROG Harpe Ace Extreme"},
		{0x1b63, 0, "ROG Harpe Ace Mini"}, {0x1b16, 0, "ROG Keris II Ace"},
		{0x1c0c, 0, "ROG Keris II Origin"}, {0x1d4c, 0, "ROG Keris II Origin KJP"},
		{0x1a70, 0x1a72, "ROG Gladius III Aimpoint"}, {0x1b0a, 0x1b0c, "ROG Gladius III EVA-02"},
		{0x197d, 0x197f, "ROG Gladius III Wireless"}, {0x1a18, 0x1a1a, "ROG Chakram X"},
		{0x1a92, 0x1a94, "ROG Harpe Ace Aim Lab Edition"}, {0x1a66, 0x1a68, "ROG Keris Wireless Aimpoint"},
		{0x1977, 0x1979, "ROG Spatha X"}, {0, 0x19f4, "TUF Gaming M4 Wireless"},
		{0, 0x1a8d, "TX Gaming Mouse"}, {0x1af3, 0x1af5, "TX Gaming Mouse Mini"},
		{0x18e3, 0x18e5, "ROG Chakram"}, {0x195e, 0x1960, "ROG Keris Wireless"},
		{0x1a57, 0x1a59, "ROG Keris EVA Edition"}, {0x1906, 0x1908, "ROG Pugio II"},
		{0x1947, 0x1949, "ROG Strix Impact II Wireless"}, {0x1c56, 0x1c57, "TUF Gaming Mini Miku Edition"},
	} {
		if a.wired != 0 {
			m[usbID{0x0b05, a.wired}] = powerModel{"asus", a.name, "鼠标", rogMouse, true}
		}
		if a.receiver != 0 {
			m[usbID{0x0b05, a.receiver}] = powerMouse("asus", a.name, rogMouse)
		}
	}
	return m
}()

// 配对 PID 与 USB 接收器 PID 分开，不能从 1ACE 推断型号。
var omniKeyboards = map[uint16]string{
	0x1a85: "ROG Azoth", 0x1c25: "ROG Azoth X", 0x1b42: "ROG Azoth Extreme",
	0x1da4: "ROG Azoth Extreme Edition 20", 0x1cf1: "ROG Azoth Extreme SE",
	0x1ab0: "ROG Strix Scope II 96 Wireless", 0x1b7a: "ROG Strix Scope II 96 RX Wireless",
	0x1b06: "ROG Falchion RX Low Profile", 0x1e5d: "ROG Strix Morph 96 Wireless",
}
var omniMice = map[uint16]string{
	0x1a94: "ROG Harpe Ace Aim Lab Edition", 0x1b65: "ROG Harpe Ace Mini",
	0x1c0e: "ROG Keris II Origin", 0x1d4e: "ROG Keris II Origin KJP",
	0x1ad7: "ROG Strix Impact III Wireless", 0x1a72: "ROG Gladius III Aimpoint",
	0x1a68: "ROG Keris Wireless Aimpoint", 0x1a6a: "ROG Keris Wireless Aimpoint",
	0x1b1a: "ROG Keris II Ace", 0x1b18: "ROG Keris II Ace", 0x1b68: "ROG Harpe Ace Extreme", 0x1b69: "ROG Harpe Ace Extreme",
}
var keychronMice = map[uint16]string{
	0xd032: "M3", 0xd033: "M3", 0xd035: "M1", 0xd036: "M3 mini", 0xd03e: "M3 mini", 0xd03b: "M2", 0xd03d: "M2 mini", 0xd03f: "M6", 0xd044: "M7",
}
