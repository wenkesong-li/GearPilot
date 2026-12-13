package main

import "syscall"

// 仅打开标准输入集合读取标识。没有协议匹配时不发送厂商命令。
func inspectThunderHID(info uintptr, d *deviceInfoData, path string, key usbID, groups map[string]device) {
	if key.vid == 0 || key.vid == 0x046d || key.vid == 0x1532 || key.vid == steelVID || key.vid == mchoseVID {
		return
	}
	h, err := openPowerHID(path, 0, 0)
	if err != nil {
		return
	}
	defer syscall.CloseHandle(h)
	if !extraMatches(h, key) {
		return
	}
	prep, c, err := extraCaps(h)
	if err != nil {
		return
	}
	defer freePreparsed.Call(prep)
	if c.UsagePage != 1 || (c.Usage != 2 && c.Usage != 6) {
		return
	}
	v, ok := thunderIdentity(key, hidProductName(h), hidString(h, getManufacturer), c.Usage)
	if !ok {
		return
	}
	v.ID = usbPhysicalID(info, d, path, key.vid, key.pid)
	// 复合鼠标常附带键盘快捷键集合，避免重复显示。
	if prev, found := groups[v.ID]; !found || prev.Info.Kind != "鼠标" {
		groups[v.ID] = v
	}
}
