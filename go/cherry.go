package main

import (
	"bytes"
	"errors"
)

const cherryVID = 0x046a

// 限定已有电量协议依据的硬件，不向其他樱桃键盘或同厂鼠标尝试命令。
var cherryKeyboards = map[uint16]string{
	0x01db: "MX 8.3 TKL Wireless",
	0x01c3: "MX 8.2 TKL Xaga",
	0x01ef: "MX 10.1 Wireless",
	0x01ac: "MX 2.0S Wireless",
	0x00ea: "MX 3.0S Wireless",
}

const keyboardReadOnly = "鼠标设置不适用于键盘，请使用键盘管理"

type cherryKeyboard struct {
	power  func() (reading, error)
	manage func(keyboardCommand) (keyboardState, error)
}

func (k *cherryKeyboard) Features() mouseFeatures {
	return mouseFeatures{Battery: true, DPIReadOnly: true, RateReadOnly: true}
}
func (k *cherryKeyboard) ReadBattery() (reading, error) { return k.power() }
func (*cherryKeyboard) ReadDPI() (dpiValue, error)      { return dpiValue{}, errUnsupported }
func (*cherryKeyboard) ReadRate() (int, error)          { return 0, errUnsupported }
func (*cherryKeyboard) SetDPI(dpiValue) (dpiValue, bool, error) {
	return dpiValue{}, false, errors.New(keyboardReadOnly)
}
func (*cherryKeyboard) SetRate(int) (int, bool, error) { return 0, false, errors.New(keyboardReadOnly) }
func (*cherryKeyboard) Close() error                   { return nil }

func newCherryKeyboard(id string, pid uint16, power func() (reading, error)) device {
	return device{ID: id, VID: cherryVID, PID: pid, Vendor: "cherry",
		Info:    modelInfo{Name: "CHERRY " + cherryKeyboards[pid], Kind: "键盘", Connection: "无线接收器", Battery: true},
		Backend: &cherryKeyboard{power: power}}
}

// 电量请求的 1..2 为命令 0x1A 和数据长度 6 的小端和。只接受完整的同命令回包。
func cherryPowerRequest() [64]byte { return [64]byte{4, 0x20, 0, 0x1a, 6} }
func isCherryPowerReply(data []byte) bool {
	q := cherryPowerRequest()
	return len(data) == len(q) && bytes.Equal(data[:7], q[:7])
}
func parseCherryPower(data []byte) (reading, error) {
	if !isCherryPowerReply(data) {
		return reading{}, errors.New("樱桃键盘电量报告格式不匹配")
	}
	if data[7] != 0 {
		return reading{}, errors.New("键盘可能已休眠或断开，唤醒键盘后重试")
	}
	if data[8] > 100 || data[9] > 2 {
		return reading{}, errors.New("樱桃键盘电量或充电状态无效")
	}
	return reading{Percent: int(data[8]), ChargeKnown: true, Charging: data[9] != 0}, nil
}
