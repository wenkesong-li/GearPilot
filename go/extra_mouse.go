package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
)

// 单次扫描的快照。关闭 HID 后，仅向桌面、托盘和 CLI 提供本次验证过的读数。
type mouseSnapshot struct {
	battery      reading
	dpi          dpiValue
	rate         int
	capabilities mouseFeatures
}

const snapshotReason = "此协议目前只支持读取，无法修改或同步设置"

func (s *mouseSnapshot) Features() mouseFeatures       { return s.capabilities }
func (s *mouseSnapshot) ReadBattery() (reading, error) { return s.battery, nil }
func (s *mouseSnapshot) ReadDPI() (dpiValue, error) {
	if s.dpi.X == 0 {
		return dpiValue{}, errors.New(s.capabilities.DPIReason)
	}
	return s.dpi, nil
}
func (s *mouseSnapshot) ReadRate() (int, error) {
	if s.rate == 0 {
		return 0, errors.New(s.capabilities.RateReason)
	}
	return s.rate, nil
}
func (*mouseSnapshot) SetDPI(dpiValue) (dpiValue, bool, error) {
	return dpiValue{}, false, errors.New(snapshotReason)
}
func (*mouseSnapshot) SetRate(int) (int, bool, error) { return 0, false, errors.New(snapshotReason) }
func (*mouseSnapshot) Close() error                   { return nil }

type reportReader func([]byte, func([]byte) bool) ([]byte, error)

func extraIdentification(id string, key usbID, p usbMouseProfile, reason string, failed bool) device {
	info := modelInfo{Name: p.name, Kind: "鼠标", Connection: "USB"}
	if p.receiver {
		info.Kind, info.Connection = "接收器", "无线接收器"
	}
	f := mouseFeatures{BatteryReason: reason, DPIReason: reason, RateReason: reason,
		DiscoveryFailed: failed, DPIReadOnly: true, RateReadOnly: true, Notes: []string{reason}}
	return device{ID: id, Vendor: p.vendor, VID: key.vid, PID: key.pid, Info: info, Caps: &f}
}

func newCompXReceiver(key usbID) bool {
	return key == (usbID{0x3554, 0xfb49}) || key.vid == 0x373b && (key.pid == 0x101b || key.pid == 0x111a || key.pid == 0x11fe)
}

func readExtraMouse(id string, key usbID, profile usbMouseProfile, read reportReader, longFeature bool) device {
	s := &mouseSnapshot{}
	reason := "当前接口只提供电量信息"
	s.capabilities = mouseFeatures{Battery: true, DPIReadOnly: true, RateReadOnly: true, DPIReason: reason, RateReason: reason,
		Notes: []string{"实验性只读支持，休眠时可能无法取得读数"}}
	var err error
	if profile.vendor == "lamzu" {
		s.battery, err = lamzuBattery(read, profile.protocol, key)
	} else if profile.protocol == compX && newCompXReceiver(key) {
		state, e := r1Query(read, 3, 0, 0)
		if e == nil && state[0] == 0 {
			return extraIdentification(id, key, profile, "接收器已连接，请唤醒鼠标后刷新。", true)
		}
		s.battery, err = r1Battery(read)
	} else if profile.protocol == mchoseClassic {
		var model usbID
		model, err = s.readClassic(key, profile.receiver, read, longFeature)
		if m, ok := classicModels[model]; ok && err == nil {
			profile.name = "MCHOSE " + m.name
		}
		if profile.receiver && err == nil {
			id += fmt.Sprintf("#model=%04x:%04x", model.vid, model.pid)
		}
	} else {
		q := batteryQuery(profile.protocol)
		if len(q) == 0 {
			err = errUnsupported
		} else {
			var b []byte
			b, err = read(q, func(r []byte) bool { _, e := parseExtraBattery(profile.protocol, key, r); return e == nil })
			if err == nil {
				s.battery, err = parseExtraBattery(profile.protocol, key, b)
			}
		}
		if err == nil && profile.protocol == compXF2 {
			s.configResult(s.readF2(read))
		}
	}
	if err == nil && profile.vendor == "lamzu" && profile.receiver && s.battery.Percent == 0 {
		return extraIdentification(id, key, profile, "接收器已连接，请唤醒鼠标后刷新。", true)
	}
	if err != nil {
		return extraIdentification(id, key, profile, "未取得有效的鼠标响应，请唤醒设备后刷新。"+err.Error(), true)
	}
	d := extraIdentification(id, key, profile, "", false)
	d.Info.Kind, d.Info.Battery, d.Caps, d.Backend = "鼠标", true, nil, s
	if profile.vendor == "lamzu" {
		d.Backend = newLamzuMouse(key, *s, read)
	}
	return d
}

func (s *mouseSnapshot) configResult(err error) {
	if err != nil {
		reason := "未取得有效的 DPI 和回报率配置。" + err.Error()
		s.capabilities.DPIReason, s.capabilities.RateReason = reason, reason
	} else {
		s.capabilities.DPIReason, s.capabilities.RateReason = snapshotReason, snapshotReason
	}
}

func batteryValue(percent, status byte) (reading, error) {
	if percent > 100 {
		return reading{}, errFrame
	}
	r := reading{Percent: int(percent), ChargeKnown: status <= 1, Charging: status == 1}
	return r, nil
}

// 返回 Windows 报告，首字节包括未编号报告的 0 占位。
func batteryQuery(protocol mouseProtocol) []byte {
	var prefix []byte
	switch protocol {
	case compX, compXF2, compXSplit:
		prefix = []byte{8, 4}
	case mchoseG3:
		prefix = []byte{0, 0x55, 0x30, 0xa5, 0x0b, 0x2e, 1, 1, 1}
	case mchoseA5:
		prefix = []byte{0, 0, 0, 2, 2, 0, 0x83}
	case mchoseV3Info:
		q, _ := mchoseReadRequest(0x0900, nil)
		return q
	case vgnDragonfly:
		prefix = []byte{0, 0x55, 0x30}
	case vgnKC2:
		prefix = []byte{0xb3, 6}
	case vgnExtreme:
		prefix = []byte{0xa0, 2, 0x25}
	case vgnKing:
		prefix = []byte{0x20, 0x11, 0, 0x28, 1, 0, 1, 0, 8}
	case atkNano:
		prefix = []byte{8, 0x7d, 0x72, 2, 0, 1, 7, 1}
	default:
		return nil
	}
	b := make([]byte, mouseReports[protocol].size)
	copy(b, prefix)
	if protocol == compX || protocol == compXF2 || protocol == compXSplit {
		b[16] = 0x55 - sumBytes(b[:16])
	}
	return b
}

func parseExtraBattery(protocol mouseProtocol, key usbID, b []byte) (reading, error) {
	spec, ok := mouseReports[protocol]
	if !ok || len(b) != spec.size || b[0] != spec.input {
		return reading{}, errFrame
	}
	switch protocol {
	case compXSplit:
		if b[1] == 4 && b[2] == 0 && sumBytes(b) == 0x55 && b[6] > 0 {
			return batteryValue(b[6], b[7])
		}
	case compX, compXF2:
		if b[1] == 4 && b[2] == 0 && sumBytes(b) == 0x55 && !bytes.Equal(b, batteryQuery(protocol)) {
			r, e := batteryValue(b[6], b[7])
			if mv := int(binary.BigEndian.Uint16(b[8:10])); mv >= 2000 && mv <= 5000 {
				r.VoltageMV = mv
			}
			return r, e
		}
	case mchoseA5:
		if b[1] == 0xa1 && b[5] == 0 && b[6] == 0x83 {
			return batteryValue(b[8], b[7])
		}
	case mchoseG3, vgnDragonfly:
		if (b[1] == 0xaa || (protocol == vgnDragonfly && b[1] == 0x55)) && b[2] == 0x30 && b[9] != 0 {
			return batteryValue(b[9], b[10])
		}
	case mchoseV3Info:
		p, e := decodeMchoseReply(0x0900, b)
		if e != nil {
			return reading{}, e
		}
		if len(p) >= 14 && binary.LittleEndian.Uint16(p) == mchoseVID {
			pid := binary.LittleEndian.Uint16(p[2:])
			receiver := key.pid == 0x101c || key.pid == 0x101d
			if (!receiver && pid == key.pid) || (receiver && pid >= 0x4000 && pid < 0x4100) {
				return batteryValue(p[12], p[11])
			}
		}
	case vgnKC2:
		if b[1] == 6 && b[20]&127 != 0 {
			return batteryValue(b[20]&127, b[20]>>7)
		}
	case vgnExtreme:
		if b[1] == 2 && b[2] == 0x25 && b[3] != 0 {
			return batteryValue(b[3], 0xff)
		}
	case vgnKing:
		if b[8] == 8 && b[17] != 0 {
			return batteryValue(b[17], 0xff)
		}
	case atkNano:
		if b[1] == 0x72 && b[2] != 0xff && b[5] == 7 && b[7] != 0 {
			return batteryValue(b[7], 0xff)
		}
	}
	return reading{}, errFrame
}

type reportSpec struct {
	page, usage   uint16
	size          int
	input, output byte
	feature       bool
}

var mouseReports = map[mouseProtocol]reportSpec{
	mchoseClassic: {0xff01, 1, 21, 0x11, 0x11, true},
	lamzuAurora:   {0xffff, 0, 65, 0, 0, true},
	mchoseA5:      {0xffff, 0, 65, 0, 0, true},
	mchoseG3:      {0xff01, 0x10, 65, 0, 0, false},
	mchoseV3Info:  {0xff01, 1, 64, 0x4d, 0x4d, false},
	compX:         {0xff02, 2, 17, 8, 8, false},
	compXF2:       {0xff02, 2, 17, 8, 8, false},
	compXSplit:    {0xff02, 2, 17, 9, 8, true},
	vgnDragonfly:  {0xff01, 0x10, 65, 0, 0, false},
	vgnKC2:        {0xffc1, 1, 64, 0xb4, 0xb3, false},
	vgnExtreme:    {0xffa0, 2, 33, 0xa0, 0xa0, false},
	vgnKing:       {0xff10, 0x10, 64, 0x20, 0x20, false},
	atkNano:       {0xff05, 1, 64, 8, 8, false},
}

func validExtraQuery(protocol mouseProtocol, q []byte) bool {
	if len(q) > 0 && bytes.Equal(q, batteryQuery(protocol)) {
		return true
	}
	return protocol == compXF2 && validCompXRead(q)
}

func validCompXRead(q []byte) bool {
	if len(q) != 17 || q[0] != 8 || q[1] != 8 || q[2] != 0 || q[3] != 0 || sumBytes(q) != 0x55 {
		return false
	}
	if !bytes.Equal(q[6:16], make([]byte, 10)) {
		return false
	}
	return (q[4] == 0 && q[5] == 6) || (q[4] >= 12 && q[4] <= 40 && q[4]%4 == 0 && q[5] == 4)
}

func sumBytes(b []byte) byte {
	var sum byte
	for _, v := range b {
		sum += v
	}
	return sum
}

// F2 Master+ 的设置按地址读取。数据本身有校验，外层 17 字节报告也有校验。
func (s *mouseSnapshot) readF2(read reportReader) error {
	block := func(addr, n byte) ([]byte, error) {
		q := make([]byte, 17)
		q[0], q[1], q[4], q[5] = 8, 8, addr, n
		q[16] = 0x55 - sumBytes(q)
		match := func(b []byte) bool {
			return len(b) == 17 && bytes.Equal(b[:6], q[:6]) && sumBytes(b) == 0x55 && !bytes.Equal(b, q)
		}
		r, e := read(q, match)
		if e != nil {
			return nil, e
		}
		if !match(r) {
			return nil, errFrame
		}
		return r[6 : 6+n], nil
	}
	header, e := block(0, 6)
	if e != nil {
		return e
	}
	for i := 0; i < 6; i += 2 {
		if header[i]+header[i+1] != 0x55 {
			return errFrame
		}
	}
	rate := map[byte]int{8: 125, 4: 250, 2: 500, 1: 1000, 16: 2000, 32: 4000, 64: 8000}[header[0]]
	if rate == 0 || header[2] > 8 || header[4] >= header[2] {
		return errFrame
	}
	stage, e := block(12+4*header[4], 4)
	if e != nil {
		return e
	}
	if stage[0] != stage[1] || sumBytes(stage) != 0x55 {
		return errFrame
	}
	dpi := (int(stage[2]>>2&3)*256 + int(stage[0]) + 1) * 50
	if dpi > 26000 {
		return errFrame
	}
	s.dpi, s.rate = dpiValue{dpi, dpi}, rate
	s.capabilities.DPIRanges = []dpiRange{{50, 26000, 50}}
	s.capabilities.PollRates = []int{125, 250, 500, 1000, 2000, 4000, 8000}
	return nil
}
