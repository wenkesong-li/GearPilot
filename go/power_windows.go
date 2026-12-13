//go:build windows

package main

import (
	"errors"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

type powerChannel struct {
	path      string
	model     powerModel
	report    byte
	size      uint16
	preferred bool
}
type powerGroup struct {
	id       string
	key      usbID
	channels map[powerProtocol][]powerChannel
}

// 少数键盘的电量查询本身会唤醒无线键盘。只在会话近期有输入时查询，
// 并保留查询时间，以免界面、托盘与唤醒重试各自反复发出相同的请求。
var lastSessionInput = systemDLL("user32.dll").NewProc("GetLastInputInfo")
var uptimeMillis = kernel32.NewProc("GetTickCount")

func sessionRecentlyActive() bool {
	info := struct{ size, tick uint32 }{size: 8}
	if ok, _, _ := lastSessionInput.Call(uintptr(unsafe.Pointer(&info))); ok == 0 {
		return false
	}
	tick, _, _ := uptimeMillis.Call()
	return uint32(tick)-info.tick <= 10_000
}

type keyboardPoll struct {
	at  time.Time
	d   device
	err error
}

type keyboardPollCache struct {
	sync.Mutex
	entries map[string]keyboardPoll
}

var slowKeyboards = keyboardPollCache{entries: make(map[string]keyboardPoll)}

func (c *keyboardPollCache) forgetDisconnected(groups map[string]*powerGroup) {
	c.Lock()
	defer c.Unlock()
	for id := range c.entries {
		if groups[id] == nil {
			delete(c.entries, id)
		}
	}
}

func (c *keyboardPollCache) query(id string, now time.Time, active bool, probe func() (device, error)) (device, error) {
	c.Lock()
	defer c.Unlock()
	if prev, ok := c.entries[id]; ok {
		delay := 10 * time.Minute
		if prev.err != nil {
			delay = 5 * time.Second
		}
		if now.Sub(prev.at) < delay {
			return prev.d, prev.err
		}
	}
	if !active {
		return device{}, errAsleep
	}
	d, err := probe()
	if err == nil {
		f := deviceFeatures(d)
		f.Notes = append(f.Notes, "接收器电量读取时间 "+now.Format("15:04")+"，查询间隔 10 分钟。")
		d.Caps = &f
	}
	c.entries[id] = keyboardPoll{at: now, d: d, err: err}
	return d, err
}

// 只接受有明确依据的厂商集合。标准键盘和鼠标输入不参与查询。
func matchPowerLayout(key usbID, path, product string, c hidCaps, has func(uintptr, byte) bool) (powerChannel, bool) {
	m, ok := powerModelForProduct(key, product)
	if !ok {
		return powerChannel{}, false
	}
	page, u := c.UsagePage, c.Usage
	mi := func(n string) bool { return hasUSBInterface(path, "mi_"+n) }
	ch := powerChannel{model: m, path: path}
	io := func(id byte, n uint16) (powerChannel, bool) {
		ch.report, ch.size = id, n
		return ch, c.InputLength == n && c.OutputLength == n && has(0, id) && has(1, id)
	}
	feature := func(id byte, n uint16) (powerChannel, bool) {
		ch.report, ch.size = id, n
		return ch, c.FeatureLength == n && has(2, id)
	}
	switch m.protocol {
	case nearlinkInfo:
		if page == 0xffa0 && u == 2 {
			return io(11, 64)
		}
	case thunderMiniPower:
		return feature(3, 64)
	case nuphyIOPower:
		if page == 1 && u == 0 && c.FeatureLength == 0 {
			return io(0, 65)
		}
	case sonixPower:
		if (key.vid == 0x05ac || key.vid == 0x0c45) && !mi("03") {
			break
		}
		if key.vid == 0x342d && key.pid == 0xe489 && !mi("02") {
			break
		}
		if page == 0xff60 && u == 0x61 {
			return io(0, 33)
		}
	case aulaHubPower:
		if page == 0xff80 && u == 1 {
			return io(0, 33)
		}
	case compxKeyboard:
		if (page == 0xff02 || page == 0xff04) && u == 2 {
			return io(0x13, 20)
		}
	case glwPower:
		ch.preferred = page == 0xff31 && u == 0x74
		if ch.preferred || (page == 1 && u == 0) {
			return io(0, 65)
		}
	case rainy75Power:
		if page == 0xff60 && u == 0x61 {
			return io(0, 257)
		}
	case vgnBeiying:
		if page == 0xff02 && u == 2 {
			return io(0x13, 20)
		}
	case akkoPower, atkKeyboard, vgnEvision:
		if page == 0xff1c && u == 0x92 {
			if m.protocol == akkoPower {
				return io(4, 64)
			}
			if mi("01") {
				if c.OutputLength == 64 {
					return io(4, 64)
				}
				return io(4, 32)
			}
		}
	case rogKeyboard:
		if key.pid == 0x1a85 && mi("02") && page == 0xff00 && (u == 1 || u == 2) {
			return io(2, 64)
		}
		if mi("01") && page == 0xff00 && u == 1 {
			return io(0, 65)
		}
	case rogMouse:
		if mi("00") && page >= 0xff00 {
			return io(0, 65)
		}
	case omniPairs:
		if !mi("02") {
			break
		}
		switch {
		case page == 0xff02 && u == 1:
			return io(1, 64)
		case page == 0xff00 && (u == 2 || u == 1):
			ch.model.protocol = rogKeyboard
			return io(2, 64)
		case page == 0xff01 && (u == 3 || u == 1):
			ch.model.protocol = rogMouse
			return io(3, 64)
		}
	case keychronRaw:
		if page == 0xff60 && u == 0x61 {
			return io(0, 33)
		}
		if (key.pid == 0xd030 || key.pid == 0xd031) && page == 0x008c && c.FeatureLength >= 16 && c.FeatureLength <= 65 {
			ch.model = powerMouse("keychron", "Keychron Link", keychronMouse)
			return feature(0x51, c.FeatureLength)
		}
	case dareuPower:
		if page == 0xc && u == 1 {
			return feature(10, 65)
		}
	case ikbcPower:
		if mi("01") && page == 0xff02 && u == 2 && c.InputLength == 0 && c.OutputLength == 0 {
			return feature(6, 8)
		}
	case apexPower:
		if page == 0xffc1 && u == 1 && c.InputLength >= 3 && c.InputLength <= 65 {
			ch.size = c.InputLength
			return ch, has(0, 0)
		}
	}
	return powerChannel{}, false
}

func powerDescriptor(h syscall.Handle, key usbID, path string) (powerChannel, bool) {
	if !extraMatches(h, key) {
		return powerChannel{}, false
	}
	prep, c, err := extraCaps(h)
	if err != nil {
		return powerChannel{}, false
	}
	defer freePreparsed.Call(prep)
	return matchPowerLayout(key, path, hidProductName(h), c, func(t uintptr, id byte) bool {
		found, err := hidHasReportID(prep, c, t, id)
		return found && err == nil
	})
}

func openPowerHID(path string, access, flags uint32) (syscall.Handle, error) {
	name, e := syscall.UTF16PtrFromString(path)
	if e != nil {
		return 0, e
	}
	return syscall.CreateFile(name, access, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil, syscall.OPEN_EXISTING, flags, 0)
}
func inspectPowerHID(info uintptr, d *deviceInfoData, path string, key usbID, groups map[string]*powerGroup) {
	h, e := openPowerHID(path, 0, 0)
	if e != nil {
		return
	}
	defer syscall.CloseHandle(h)
	ch, ok := powerDescriptor(h, key, path)
	if !ok {
		return
	}
	id := usbPhysicalID(info, d, path, key.vid, key.pid)
	if strings.EqualFold(id, path) {
		return
	}
	g := groups[id]
	if g == nil {
		g = &powerGroup{id, key, make(map[powerProtocol][]powerChannel)}
		groups[id] = g
	}
	if g.key == key {
		g.channels[ch.model.protocol] = append(g.channels[ch.model.protocol], ch)
	}
}

var powerInput = hidDLL.NewProc("HidD_GetInputReport")

func (ch powerChannel) exchange(key usbID, q []byte, match func([]byte) bool) ([]byte, error) {
	if len(q) == 0 || len(q) > int(ch.size) || q[0] != ch.report {
		return nil, errFrame
	}
	access, flags := uint32(syscall.GENERIC_READ|syscall.GENERIC_WRITE), uint32(syscall.FILE_FLAG_OVERLAPPED)
	switch ch.model.protocol {
	case ikbcPower, apexPower, dareuPower, keychronMouse, thunderMiniPower:
		access, flags = 0, 0
	}
	h, err := openPowerHID(ch.path, access, flags)
	if err != nil {
		return nil, err
	}
	defer syscall.CloseHandle(h)
	if current, ok := powerDescriptor(h, key, ch.path); !ok || current != ch {
		return nil, errFrame
	}
	packet := make([]byte, ch.size)
	copy(packet, q)
	switch ch.model.protocol {
	case ikbcPower, apexPower:
		proc := getFeature
		if ch.model.protocol == apexPower {
			proc = powerInput
		}
		if ok, _, err := proc.Call(uintptr(h), uintptr(unsafe.Pointer(&packet[0])), uintptr(len(packet))); ok == 0 {
			return nil, err
		}
		if ch.model.protocol == ikbcPower && packet[0] == 0 {
			packet[0] = 6
		}
		if !match(packet) {
			return nil, errFrame
		}
		return packet, nil
	case dareuPower, keychronMouse, thunderMiniPower:
		if ok, _, err := setFeature.Call(uintptr(h), uintptr(unsafe.Pointer(&packet[0])), uintptr(len(packet))); ok == 0 {
			return nil, err
		}
		for i := 0; i < 6; i++ {
			time.Sleep(40 * time.Millisecond)
			reply := make([]byte, ch.size)
			reply[0] = ch.report
			if ok, _, err := getFeature.Call(uintptr(h), uintptr(unsafe.Pointer(&reply[0])), uintptr(len(reply))); ok == 0 {
				return nil, err
			}
			if match(reply) {
				return reply, nil
			}
		}
		return nil, errAsleep
	}
	timeout := 850 * time.Millisecond
	if ch.model.protocol == atkKeyboard || ch.model.protocol == vgnEvision {
		timeout = 2500 * time.Millisecond
	}
	return exchangeHIDReport(h, packet, len(packet), func(b []byte) bool { return len(b) == len(packet) && match(b) }, timeout, nil)
}

func (g *powerGroup) reader(p powerProtocol) (powerChannel, reportReader, error) {
	paths := g.channels[p]
	if p == glwPower && len(paths) == 2 && paths[0].preferred != paths[1].preferred {
		if paths[1].preferred {
			paths = paths[1:]
		} else {
			paths = paths[:1]
		}
	}
	if len(paths) != 1 {
		return powerChannel{}, nil, errors.New("未找到唯一的电量接口")
	}
	ch := paths[0]
	return ch, func(q []byte, match func([]byte) bool) ([]byte, error) { return ch.exchange(g.key, q, match) }, nil
}

func (g *powerGroup) devices() []device {
	var paired map[powerProtocol]uint16
	if powerModels[g.key].protocol == omniPairs {
		_, read, err := g.reader(omniPairs)
		if err != nil {
			return nil
		}
		b, err := read(powerRequest(omniPairs, 0, 1), func(b []byte) bool { _, err := omniDevices(b); return err == nil })
		if err != nil {
			return nil
		}
		paired, err = omniDevices(b)
		if err != nil {
			return nil
		}
	}
	var devices []device
	for p := range g.channels {
		if p == omniPairs {
			continue
		}
		ch, read, err := g.reader(p)
		if err != nil {
			continue
		}
		m := ch.model
		if paired != nil {
			pid := paired[p]
			if pid == 0 {
				continue
			}
			if p == rogMouse {
				m = powerMouse("asus", omniMice[pid], p)
			} else {
				m = powerKeyboard("asus", omniKeyboards[pid], p)
			}
		}
		probe := func() (device, error) {
			return readPowerChannel(g.id, g.key, m, ch.report, paired[p], read)
		}
		var d device
		slow := p == glwPower || p == atkKeyboard || p == vgnEvision || p == compxKeyboard || p == vgnBeiying
		if !m.wired && slow {
			d, err = slowKeyboards.query(g.id, time.Now(), sessionRecentlyActive(), probe)
		} else {
			d, err = probe()
		}
		if err == nil {
			devices = append(devices, d)
		} else if p == nearlinkInfo || p == thunderMiniPower || (m.kind == "键盘" && (slow || p == rainy75Power) && m.vendor != "generic") {
			devices = append(devices, unavailablePower(g.id, g.key, m))
		}
	}
	return devices
}
