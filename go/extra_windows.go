//go:build windows

package main

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

type extraGroup struct {
	id      string
	key     usbID
	profile usbMouseProfile
	paths   []string
	inputs  []string
}

func extraPathID(path string) (usbID, bool) {
	var key usbID
	_, part, found := strings.Cut(path, "#vid_")
	if !found || len(part) < 13 {
		return key, false
	}
	if n, e := fmt.Sscanf(part[:13], "%04x&pid_%04x", &key.vid, &key.pid); e != nil || n != 2 {
		return key, false
	}
	if _, ok := extraMice[key]; ok {
		return key, true
	}
	switch key.vid {
	case 0x1532:
		return key, !supportedRazerPID(key.pid, true)
	case mchoseVID:
		return key, !mchoseUSBSupported(key.vid, key.pid)
	case 0x5253, 0x41e4, 0x2023, 0x391d, 0x3554, 0x373b, 0x372e, 0x9981, 0x25a7:
		return key, true
	}
	return key, false
}

func hidProductName(h syscall.Handle) string {
	return hidString(h, getProduct)
}

var getManufacturer = hidDLL.NewProc("HidD_GetManufacturerString")

func hidString(h syscall.Handle, proc *syscall.LazyProc) string {
	var buf [256]uint16
	r, _, _ := proc.Call(uintptr(h), uintptr(unsafe.Pointer(&buf[0])), unsafe.Sizeof(buf))
	if r == 0 {
		return ""
	}
	return strings.TrimSpace(syscall.UTF16ToString(buf[:]))
}

// 未收录的产品只通过鼠标集合和明确的产品系列显示名称，不发送厂商命令。
func extraProductVendor(vid uint16, name string) string {
	n := strings.ToLower(name)
	for _, exclude := range []string{"keyboard", "keypad", "headset", "dongle", "receiver", "dock", "mousepad", "键盘", "耳机"} {
		if strings.Contains(n, exclude) {
			return ""
		}
	}
	brand, model, ok := strings.Cut(n, " ")
	if !ok {
		return ""
	}
	var prefixes []string
	switch brand {
	case "razer":
		if vid != 0x1532 {
			return ""
		}
		prefixes = []string{"deathadder", "viper", "basilisk", "cobra", "naga", "orochi", "mamba", "lancehead", "atheris", "pro click", "boomslang", "taipan", "diamondback"}
	case "mchose":
		prefixes = []string{"a5", "a7", "a9", "g3", "g7", "l7", "m7", "k5", "k7 ", "r7", "v7"}
	case "lamzu":
		prefixes = []string{"maya", "atlantis", "tachi", "inca", "thorn", "paro", "orcus", "mini", "lx11", "dm198"}
	case "vgn":
		prefixes = []string{"dragonfly", "f1", "f2", "falcon", "蜻蜓"}
	case "vxe":
		prefixes = []string{"r1", "mad r"}
	case "atk":
		prefixes = []string{"f1", "x1", "a9 ", "a9-", "z1", "blazing sky"}
	default:
		return ""
	}
	for _, prefix := range prefixes {
		if strings.HasPrefix(model+" ", prefix) {
			return brand
		}
	}
	return ""
}

func extraMatches(h syscall.Handle, key usbID) bool {
	var a hidAttributes
	a.Size = uint32(unsafe.Sizeof(a))
	r, _, _ := getHIDAttributes.Call(uintptr(h), uintptr(unsafe.Pointer(&a)))
	if r == 0 || key != (usbID{a.Vendor, a.Product}) {
		return false
	}
	if key.vid == 0x25a7 && lamzuMice[key].protocol == compXSplit {
		product := hidProductName(h)
		return lamzuOG(key, product) || (key.pid == 0xfa7c && product == "VGN F1" && hidString(h, getManufacturer) == "Compx")
	}
	if key.vid == 0x0bda {
		return realtekMouse(hidProductName(h)) != ""
	}
	if key.vid == 0xa8a5 {
		return strings.Contains(strings.ToUpper(hidProductName(h)), "MCHOSE")
	}
	return true
}

func realtekMouse(product string) string {
	switch strings.ToLower(product) {
	case "a5 ultra", "mchose a5 ultra":
		return "MCHOSE A5 Ultra"
	case "g3 mouse 4k", "mchose g3 ultra 4k":
		return "MCHOSE G3 Ultra 4K"
	case "g3 mouse 8k", "mchose g3 ultra 8k":
		return "MCHOSE G3 Ultra 8K"
	}
	return ""
}

func extraCaps(h syscall.Handle) (uintptr, hidCaps, error) {
	var prep uintptr
	var caps hidCaps
	if r, _, e := getPreparsed.Call(uintptr(h), uintptr(unsafe.Pointer(&prep))); r == 0 || prep == 0 {
		return 0, caps, windowsError("读取 HID 描述符", e)
	}
	if r, _, _ := getCaps.Call(prep, uintptr(unsafe.Pointer(&caps))); r != 0x00110000 {
		freePreparsed.Call(prep)
		return 0, caps, errFrame
	}
	return prep, caps, nil
}

func extraLayout(protocol mouseProtocol, caps hidCaps, has func(uintptr, byte) bool) (ok, longFeature bool) {
	spec, known := mouseReports[protocol]
	if !known || caps.UsagePage != spec.page || ((spec.usage != 0 || protocol == lamzuAurora) && caps.Usage != spec.usage) {
		return false, false
	}
	if spec.feature {
		if int(caps.FeatureLength) != spec.size && !(protocol == mchoseClassic && caps.FeatureLength == 65) {
			return false, false
		}
		if !has(2, spec.output) {
			return false, false
		}
		return true, protocol == mchoseClassic && caps.FeatureLength == 65 && has(2, 0x12)
	}
	return int(caps.InputLength) == spec.size && int(caps.OutputLength) == spec.size && has(0, spec.input) && has(1, spec.output), false
}

func extraDescriptor(prep uintptr, caps hidCaps, protocol mouseProtocol) (bool, bool) {
	return extraLayout(protocol, caps, func(kind uintptr, id byte) bool {
		ok, err := hidHasReportID(prep, caps, kind, id)
		return ok && err == nil
	})
}

func inspectExtraHID(info uintptr, d *deviceInfoData, path string, key usbID, groups map[string]*extraGroup) {
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return
	}
	h, err := syscall.CreateFile(p, 0, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil, syscall.OPEN_EXISTING, 0, 0)
	if err != nil {
		return
	}
	defer syscall.CloseHandle(h)
	if !extraMatches(h, key) {
		return
	}
	prep, caps, e := extraCaps(h)
	if e != nil {
		return
	}
	defer freePreparsed.Call(prep)
	if key == (usbID{0x373b, 0x111a}) && (!hasUSBInterface(strings.ToLower(path), "mi_01") || caps.FeatureLength != 0) {
		return
	}
	name := hidProductName(h)
	vendor := extraProductVendor(key.vid, name)
	profile, known := extraMice[key]
	if lamzuOG(key, name) {
		profile, known = lamzuMice[key], true
	}
	if key.vid == 0x3554 {
		manufacturer := hidString(h, getManufacturer)
		if ml6, ok := thunderML6(key, name, manufacturer); ok {
			profile, known = ml6, true
		} else if thunderBrand(name) || thunderBrand(manufacturer) {
			return
		}
	}
	if key.vid == 0x0bda {
		profile.name = realtekMouse(name)
	}
	if !known {
		if caps.UsagePage != 1 || caps.Usage != 2 || vendor == "" {
			return
		}
		profile = usbMouseProfile{vendor: vendor, name: name}
	}
	if key == (usbID{0x373b, 0x11d9}) && caps.UsagePage == 0xff05 {
		profile.protocol, profile.name = atkNano, "ATK X1 V2"
	}
	id := usbPhysicalID(info, d, path, key.vid, key.pid)
	if profile.protocol == compXSplit && !strings.HasPrefix(id, fmt.Sprintf("usb\\vid_25a7&pid_%04x\\", key.pid)) {
		return
	}
	g := groups[id]
	if g == nil {
		g = &extraGroup{id: id, key: key, profile: profile}
		groups[id] = g
	}
	if profile.protocol == compXSplit && splitInput(prep, caps) {
		g.inputs = append(g.inputs, path)
	}
	if ok, _ := extraDescriptor(prep, caps, profile.protocol); ok {
		g.profile = profile
		if vendor == profile.vendor && profile.protocol != mchoseClassic && profile.protocol != compXSplit {
			g.profile.name = name
		}
		g.paths = append(g.paths, path)
	}
}

// Windows 的 Feature 缓冲区可能被 M HUB 同时使用。仅发已知的查询并拒绝回显。
func readExtraFeature(h syscall.Handle, protocol mouseProtocol, q []byte, match func([]byte) bool) ([]byte, error) {
	if !((protocol == mchoseClassic && (bytes.Equal(q, classicRequest(false)) || bytes.Equal(q, classicRequest(true)))) ||
		(protocol == lamzuAurora && validLamzuQuery(q)) ||
		(protocol == mchoseA5 && bytes.Equal(q, batteryQuery(mchoseA5)))) {
		return nil, errUnsupported
	}
	if r, _, e := setFeature.Call(uintptr(h), uintptr(unsafe.Pointer(&q[0])), uintptr(len(q))); r == 0 {
		return nil, windowsError("发送 HID 查询", e)
	}
	for i := 0; i < 4; i++ {
		time.Sleep(55 * time.Millisecond)
		b := make([]byte, len(q))
		b[0] = q[0]
		if r, _, e := getFeature.Call(uintptr(h), uintptr(unsafe.Pointer(&b[0])), uintptr(len(b))); r == 0 {
			return nil, windowsError("读取 HID 数据", e)
		}
		if !bytes.Equal(b, q) && match(b) {
			return b, nil
		}
	}
	return nil, errors.New("鼠标休眠或未返回匹配的报告")
}

func (g *extraGroup) probe() device {
	unavailable := func(reason string, failed bool) device {
		return extraIdentification(g.id, g.key, g.profile, reason, failed)
	}
	if len(g.paths) == 0 {
		return unavailable("已识别鼠标，当前接口没有匹配的只读通道", false)
	}
	if len(g.paths) != 1 {
		return unavailable("检测到多个相同的控制通道，已跳过读取", true)
	}
	p, e := syscall.UTF16PtrFromString(g.paths[0])
	if e != nil {
		return unavailable(e.Error(), true)
	}
	protocol := g.profile.protocol
	spec := mouseReports[protocol]
	share, flags := uint32(syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE), uint32(syscall.FILE_FLAG_OVERLAPPED)
	if spec.feature {
		share, flags = syscall.FILE_SHARE_READ, 0
	}
	h, e := syscall.CreateFile(p, syscall.GENERIC_READ|syscall.GENERIC_WRITE, share, nil, syscall.OPEN_EXISTING, flags, 0)
	if e != nil {
		return unavailable(windowsError("打开鼠标控制通道失败，请关闭占用通道的厂商软件后刷新", e).Error(), true)
	}
	retained := false
	defer func() {
		if !retained {
			syscall.CloseHandle(h)
		}
	}()
	if !extraMatches(h, g.key) || (protocol == compXSplit && !g.matchesSplitBrand(h)) {
		return unavailable("设备已更换，请重新扫描", true)
	}
	prep, caps, e := extraCaps(h)
	if e != nil {
		return unavailable(e.Error(), true)
	}
	defer freePreparsed.Call(prep)
	ok, long := extraDescriptor(prep, caps, protocol)
	if !ok {
		return unavailable("设备描述符已变化，请重新扫描", true)
	}
	if g.profile.vendor == "thunderobot" {
		if _, ok := thunderML6(g.key, hidProductName(h), hidString(h, getManufacturer)); !ok {
			return unavailable("鼠标标识已变化，请重新扫描", true)
		}
	}
	if protocol == compX && a9Compx(g.key) {
		d := g.probeA9HID(h)
		retained = d.Backend != nil
		return d
	}
	if protocol == compX && g.profile.vendor == "vxe" && r1PowerDevice(g.key) {
		d := g.probeR1HID(h)
		retained = d.Backend != nil
		return d
	}
	read := func(q []byte, match func([]byte) bool) ([]byte, error) {
		if protocol == compXSplit {
			return g.readSplit(h, q, match)
		}
		if spec.feature {
			return readExtraFeature(h, protocol, q, match)
		}
		if g.profile.vendor == "lamzu" && lamzuCompXQuery(q) {
			if protocol != compX || !g.matchesLamzu(h) {
				return nil, errUnsupported
			}
			return exchangeHIDReport(h, q, spec.size, match, 450*time.Millisecond, nil)
		}
		if !validExtraQuery(protocol, q) && !(protocol == compX && newCompXReceiver(g.key) && bytes.Equal(q, r1Packet(3, 0, 0, nil))) {
			return nil, errUnsupported
		}
		timeout := 450 * time.Millisecond
		if protocol == mchoseV3Info {
			// V3 无线接收器唤醒后可能延迟约一秒才返回设备信息。
			timeout = 1500 * time.Millisecond
		}
		b, err := exchangeHIDReport(h, q, spec.size, match, timeout, nil)
		if err != nil && g.key == (usbID{0x373b, 0x12a7}) && bytes.Equal(q, batteryQuery(compX)) {
			return readHIDResponse(h, 17, match, 900*time.Millisecond, nil, func(time.Time) error { return sendATKControl(h, q) })
		}
		return b, err
	}
	d := readExtraMouse(g.id, g.key, g.profile, read, long)
	if m, ok := d.Backend.(*lamzuMouse); ok {
		retained = g.retainLamzu(h, m)
		return d
	}
	if protocol != compX || !isF1Pro(g.key) || g.profile.vendor != "vgn" {
		return d
	}
	s, ok := d.Backend.(*mouseSnapshot)
	if !ok {
		// 接收器可能缓存上次配置，必须先确认鼠标在线。有线直连可独立读取档位。
		if g.profile.receiver {
			return d
		}
		s = &mouseSnapshot{capabilities: mouseFeatures{BatteryReason: "有线连接未提供电量"}}
	}
	configRead := func(q []byte, match func([]byte) bool) ([]byte, error) {
		if !validCompXRead(q) {
			return nil, errUnsupported
		}
		return exchangeHIDReport(h, q, 17, match, 700*time.Millisecond, nil)
	}
	write := func(q []byte) error {
		if !extraMatches(h, g.key) || len(q) != 17 || q[0] != 8 || q[1] != 7 || q[2] != 0 || q[3] != 0 || sumBytes(q) != 0x55 {
			return errUnsupported
		}
		if !(q[4] == 4 && q[5] == 2 && q[6] < 6 && q[6]+q[7] == 0x55) && !(q[4] >= 12 && q[4] <= 32 && q[4]%4 == 0 && q[5] == 4 && sumBytes(q[6:10]) == 0x55) {
			return errUnsupported
		}
		return sendCompXReport(h, q)
	}
	f1, err := newF1Mouse(s, configRead, write, func() error { return syscall.CloseHandle(h) })
	if err != nil {
		s.capabilities.DPIReason = "未能校验蜻蜓 F1 Pro 的档位表，请唤醒鼠标并退出 VGN HUB 后刷新。" + err.Error()
		return d
	}
	retained = true
	d.Caps = nil
	d.Backend = f1
	return d
}

func sendCompXReport(h syscall.Handle, q []byte) error {
	tx, err := startHIDIO(h, append([]byte(nil), q...), true)
	if err != nil {
		return err
	}
	defer tx.close()
	if err := waitHIDTransfer(tx, time.Now().Add(700*time.Millisecond)); err != nil {
		return err
	}
	if int(tx.n) != len(q) {
		return errFrame
	}
	return nil
}

func (g *extraGroup) probeR1HID(h syscall.Handle) device {
	// 首包按常规异步方式读取。唤醒后未应答时改用先完成输出、再读取输入的顺序。
	retryPower := false
	read := func(q []byte, match func([]byte) bool) ([]byte, error) {
		if !validR1Read(g.key, q) {
			return nil, errUnsupported
		}
		if q[1] == 4 && retryPower {
			if err := flushWindowsHIDInput(h); err != nil {
				return nil, err
			}
			if err := sendCompXReport(h, q); err != nil {
				return nil, err
			}
			// 已清过输入队列。此处再次清理会丢掉刚收到的无线答复。
			return readHIDResponse(h, 17, match, 1300*time.Millisecond,
				func(syscall.Handle) error { return nil }, func(time.Time) error { return nil })
		}
		b, err := exchangeHIDReport(h, q, 17, match, 850*time.Millisecond, nil)
		retryPower = q[1] == 4 && err != nil
		return b, err
	}
	write := func(q []byte) error {
		if !validR1Write(g.key, q) || !extraMatches(h, g.key) {
			return errUnsupported
		}
		return sendCompXReport(h, q)
	}
	return probeR1(g.id, g.key, g.profile, read, write, func() error { return syscall.CloseHandle(h) })
}

func splitInput(prep uintptr, caps hidCaps) bool {
	if caps.UsagePage != 0xff01 || caps.Usage != 0 || caps.InputLength != 17 {
		return false
	}
	ok, e := hidHasReportID(prep, caps, 0, 9)
	return ok && e == nil
}

func (g *extraGroup) matchesSplitBrand(h syscall.Handle) bool {
	return (g.profile.vendor == "lamzu") == lamzuOG(g.key, hidProductName(h))
}

// 25A7:FA7B / FA7C 还用于其他品牌。只有同一物理设备上的唯一一对集合才能收发。
func (g *extraGroup) readSplit(tx syscall.Handle, q []byte, match func([]byte) bool) ([]byte, error) {
	if len(g.inputs) != 1 || g.inputs[0] == g.paths[0] || !(validExtraQuery(compXSplit, q) || (g.profile.vendor == "lamzu" && lamzuCompXQuery(q))) {
		return nil, errUnsupported
	}
	p, err := syscall.UTF16PtrFromString(g.inputs[0])
	if err != nil {
		return nil, err
	}
	rx, err := syscall.CreateFile(p, syscall.GENERIC_READ, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil, syscall.OPEN_EXISTING, syscall.FILE_FLAG_OVERLAPPED, 0)
	if err != nil {
		return nil, windowsError("打开鼠标输入通道", err)
	}
	defer syscall.CloseHandle(rx)
	if !extraMatches(rx, g.key) || !g.matchesSplitBrand(rx) {
		return nil, errUnsupported
	}
	prep, caps, err := extraCaps(rx)
	if err != nil {
		return nil, err
	}
	defer freePreparsed.Call(prep)
	if !splitInput(prep, caps) {
		return nil, errUnsupported
	}
	return readHIDResponse(rx, 17, match, 450*time.Millisecond, nil, func(time.Time) error {
		if r, _, e := setFeature.Call(uintptr(tx), uintptr(unsafe.Pointer(&q[0])), uintptr(len(q))); r == 0 {
			return windowsError("查询鼠标电量", e)
		}
		return nil
	})
}
