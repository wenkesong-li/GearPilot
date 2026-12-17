//go:build windows

package main

import (
	"encoding/binary"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

// Windows 缓存的蓝牙电量只用于已连接的输入设备。属性缺失时不尝试配对或主动连接。
var (
	btPowerKey     = devicePropertyKey{guid{0x104ea319, 0x6ee2, 0x4701, [8]byte{0xbd, 0x47, 0x8d, 0xdb, 0xf4, 0x25, 0xbb, 0xe5}}, 2}
	btConnectedKey = devicePropertyKey{guid{0x83da6326, 0x97a6, 0x4088, [8]byte{0x94, 0x53, 0xa1, 0x92, 0x3f, 0x57, 0x3b, 0x29}}, 15}
	btCategoryKey  = devicePropertyKey{guid{0x78c34fc8, 0x104a, 0x4aca, [8]byte{0x9e, 0xa4, 0x52, 0x4d, 0x52, 0x99, 0x6e, 0x57}}, 90}
	btClassKey     = devicePropertyKey{guid{0x2bd67d8b, 0x8beb, 0x48d5, [8]byte{0x87, 0xe0, 0x6c, 0xda, 0x34, 0x28, 0x04, 0x0a}}, 10}
	nodeStatus     = cfgmgr.NewProc("CM_Get_DevNode_Status")
)

func bluetoothProperty(info uintptr, d *deviceInfoData, key *devicePropertyKey, want uint32) []byte {
	var b [1024]byte
	var t, n uint32
	ok, _, _ := getDeviceProperty.Call(info, uintptr(unsafe.Pointer(d)), uintptr(unsafe.Pointer(key)), uintptr(unsafe.Pointer(&t)), uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), uintptr(unsafe.Pointer(&n)), 0)
	if ok == 0 || t != want || n > uint32(len(b)) {
		return nil
	}
	return b[:n]
}

func bluetoothKind(categories []byte, class []byte) string {
	var mouse, keyboard bool
	if len(categories)%2 != 0 {
		return ""
	}
	words := make([]uint16, len(categories)/2)
	for i := range words {
		words[i] = binary.LittleEndian.Uint16(categories[2*i:])
	}
	for _, s := range strings.Split(string(utf16.Decode(words)), "\x00") {
		switch s {
		case "Input.Mouse":
			mouse = true
		case "Input.Keyboard":
			keyboard = true
		case "Input.Gaming", "Audio.Headphones", "Communication.Headset":
			return ""
		}
	}
	if keyboard {
		return "键盘"
	}
	if mouse {
		return "鼠标"
	}
	if len(class) == 4 {
		c := binary.LittleEndian.Uint32(class)
		if c>>8&31 == 5 {
			switch c >> 6 & 3 {
			case 1:
				return "键盘"
			case 2:
				return "鼠标"
			}
		}
	}
	return ""
}

func bluetoothVendor(name string) string {
	// 名称仅用于显示品牌，不能据此授权厂商协议。
	first, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(name)), " ")
	if thunderBrand(name) {
		return "thunderobot"
	}
	switch first {
	case "logitech", "logi", "罗技":
		return "logitech"
	case "aula", "狼蛛":
		return "aula"
	case "ajazz", "黑爵":
		return "ajazz"
	case "mchose", "迈从":
		return "mchose"
	case "rog", "asus":
		return "asus"
	case "lamzu", "兰族":
		return "lamzu"
	case "wobkey", "keychron", "nuphy", "razer", "atk", "rk", "epomaker", "steelseries", "lofree", "ikbc", "akko", "dareu", "msi", "redragon", "monsgeek", "cidoo", "weikav", "meletrix", "vgn", "vxe":
		return first
	}
	return "generic"
}

func bluetoothEntry(info uintptr, d *deviceInfoData) (device, bool) {
	level := bluetoothProperty(info, d, &btPowerKey, 3) // DEVPROP_TYPE_BYTE
	if len(level) != 1 || level[0] > 100 {
		return device{}, false
	}
	connected := bluetoothProperty(info, d, &btConnectedKey, 0x11)
	if len(connected) == 1 && connected[0] == 0 {
		return device{}, false
	}
	var status, problem uint32
	ret, _, _ := nodeStatus.Call(uintptr(unsafe.Pointer(&status)), uintptr(unsafe.Pointer(&problem)), uintptr(d.DevInst), 0)
	if ret != 0 || status&0x02000000 != 0 || problem != 0 {
		return device{}, false
	}
	kind := bluetoothKind(bluetoothProperty(info, d, &btCategoryKey, 0x2012), bluetoothProperty(info, d, &btClassKey, 7))
	container := hidContainerID(info, d)
	if kind == "" || container == "" || container == "00000000-0000-0000-ffffffffffffffff" {
		return device{}, false
	}
	name := propertyString(info, d, 12)
	if name == "" {
		name = propertyString(info, d, 0)
	}
	name = cleanLabel(name)
	if name == "" {
		name = "蓝牙" + kind
	}
	m := powerModel{vendor: bluetoothVendor(name), name: name, kind: kind}
	return powerDevice("bluetooth:"+container, usbID{}, m, "蓝牙", reading{Percent: int(level[0])}, "电量来自 Windows 蓝牙设备属性，更新频率由系统决定。"), true
}

func windowsBluetoothPower() []device {
	var result []device
	seen := map[string]bool{}
	for _, bus := range []string{"BTHLE", "BTHENUM", "BTHLEDEVICE"} {
		name, _ := syscall.UTF16PtrFromString(bus)
		info, _, _ := getClassDevs.Call(0, uintptr(unsafe.Pointer(name)), 0, 2|4)
		if info == uintptr(syscall.InvalidHandle) {
			continue
		}
		for i := 0; ; i++ {
			var d deviceInfoData
			d.Size = uint32(unsafe.Sizeof(d))
			ok, _, _ := enumInfo.Call(info, uintptr(i), uintptr(unsafe.Pointer(&d)))
			if ok == 0 {
				break
			}
			if dev, valid := bluetoothEntry(info, &d); valid && !seen[dev.ID] {
				seen[dev.ID] = true
				result = append(result, dev)
			}
		}
		destroyInfo.Call(info)
	}
	return result
}

func mergeBluetooth(existing, bluetooth []device) []device {
	// 同一物理设备首选 HID++，系统电量仅作回退。不同容器的同名键鼠必须保留。
	byID := map[string]int{}
	for i, d := range existing {
		if container, ok := strings.CutPrefix(d.ID, "bluetooth:046d:"); ok {
			base, _, _ := strings.Cut(container, "#")
			byID["bluetooth:"+base] = i
		}
	}
	for _, d := range bluetooth {
		if i, ok := byID[d.ID]; ok {
			if r, e := readDevice(d); e == nil {
				existing[i].systemPower = &r
			}
		} else {
			existing = append(existing, d)
		}
	}
	return existing
}
