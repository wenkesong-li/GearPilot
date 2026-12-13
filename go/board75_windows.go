//go:build windows

package main

import (
	"errors"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var ak820Receiver = usbID{0x0c45, 0xfdfd}
var boardModels = map[usbID]struct{ model, vendor, name string }{
	{0x258a, 0x010c}: {"f75", "aula", "AULA F75"},
	ak820Receiver:    {"ak820", "ajazz", "AJAZZ AK820 Pro"},
	{0x3837, 0x2021}: {"g75", "mchose", "MCHOSE G75 V2"},
}

type boardChannel struct {
	key           usbID
	path, product string
	preferred     bool
}

func boardLayout(key usbID, path, product string, caps hidCaps, has func(uintptr, byte) bool) bool {
	name := strings.ToUpper(strings.TrimSpace(product))
	switch boardModels[key].model {
	case "f75":
		// The 520-byte feature report is the control collection. The F75 matrix
		// and config signature are checked separately before every operation.
		if strings.Contains(name, "MAX") || strings.Contains(name, "PRO") || strings.Contains(name, "MOUSE") {
			return false
		}
		return caps.UsagePage >= 0xff00 && caps.FeatureLength == 520 && has(2, 6)
	case "ak820":
		if name != "2.4G DONGLE" && name != "AJAZZ AK820 PRO" && name != "AK820 PRO" {
			return false
		}
		return hasUSBInterface(path, "mi_03") && caps.UsagePage == 0xff60 && caps.Usage == 0x61 && caps.InputLength == 33 && caps.OutputLength == 33 && has(0, 0) && has(1, 0)
	case "g75":
		if strings.Contains(name, "BOOT") || strings.Contains(name, "PRO") || strings.Contains(name, "MOUSE") {
			return false
		}
		supported := caps.UsagePage == 1 && caps.Usage == 0 || caps.UsagePage == 0xff00 && caps.Usage == 1
		return supported && caps.InputLength == 65 && caps.OutputLength == 65 && has(0, 0) && has(1, 0)
	}
	return false
}

func boardDescriptor(h syscall.Handle, key usbID, path string) (boardChannel, bool) {
	if !extraMatches(h, key) {
		return boardChannel{}, false
	}
	prep, caps, e := extraCaps(h)
	if e != nil {
		return boardChannel{}, false
	}
	defer freePreparsed.Call(prep)
	product := hidProductName(h)
	ok := boardLayout(key, path, product, caps, func(kind uintptr, id byte) bool {
		found, e := hidHasReportID(prep, caps, kind, id)
		return found && e == nil
	})
	return boardChannel{key, path, product, caps.UsagePage == 1}, ok
}

func inspectBoard(info uintptr, d *deviceInfoData, path string, key usbID, groups map[string][]boardChannel) {
	h, e := openPowerHID(path, 0, 0)
	if e != nil {
		return
	}
	defer syscall.CloseHandle(h)
	ch, ok := boardDescriptor(h, key, path)
	if !ok {
		return
	}
	id := usbPhysicalID(info, d, path, key.vid, key.pid)
	if !strings.EqualFold(id, path) {
		groups[id] = append(groups[id], ch)
	}
}

func attachBoards(devices []device, groups map[string][]boardChannel) []device {
	for id, paths := range groups {
		if len(paths) == 2 && paths[0].preferred != paths[1].preferred {
			if paths[0].preferred {
				paths = paths[:1]
			} else {
				paths = paths[1:]
			}
		}
		if len(paths) != 1 {
			continue
		}
		ch := paths[0]
		model := boardModels[ch.key]
		configure := func(c boardCommand) (boardReply, error) { return ch.configure(id, c) }
		if ch.key == ak820Receiver {
			// A live power reply on this receiver is required. Do not turn an
			// unpaired dongle or a sleeping keyboard into an online editor.
			for i, d := range devices {
				if d.ID == id && d.VID == ch.key.vid && d.PID == ch.key.pid && d.Vendor == model.vendor && d.Info.Kind == "键盘" {
					devices[i].Board = model.model
					devices[i].configure = configure
					caps := deviceFeatures(d)
					caps.Notes = []string{"2.4G 接收器支持单键设置。设备没有键位读回功能。"}
					devices[i].Caps = &caps
				}
			}
			continue
		}
		snapshot := &mouseSnapshot{battery: reading{PercentUnknown: true}, capabilities: mouseFeatures{DPIReadOnly: true, RateReadOnly: true, Notes: []string{"USB 板载管理接口，请在预览时核对键盘型号和布局。"}}}
		devices = append(devices, device{ID: id, VID: ch.key.vid, PID: ch.key.pid, Vendor: model.vendor,
			Board: model.model, configure: configure, Backend: snapshot, Info: modelInfo{Name: model.name, Connection: "USB 有线", Kind: "键盘"}})
	}
	return devices
}

func (ch boardChannel) configure(id string, c boardCommand) (boardReply, error) {
	if c.Model != boardModels[ch.key].model {
		return boardReply{}, errBoardLayout
	}
	access, flags := uint32(syscall.GENERIC_READ|syscall.GENERIC_WRITE), uint32(syscall.FILE_FLAG_OVERLAPPED)
	if c.Model == "f75" {
		access, flags = 0, 0
	}
	h, e := openPowerHID(ch.path, access, flags)
	if e != nil {
		return boardReply{}, e
	}
	defer syscall.CloseHandle(h)
	current, ok := boardDescriptor(h, ch.key, ch.path)
	if !ok || current != ch {
		return boardReply{}, errBoardLayout
	}
	return applyBoard(id+"\x00"+ch.path+"\x00"+ch.product, c, windowsBoard{h})
}

type windowsBoard struct{ h syscall.Handle }

func (p windowsBoard) feature(q []byte, read bool) ([]byte, error) {
	if len(q) != 520 || q[0] != 6 {
		return nil, errFrame
	}
	time.Sleep(20 * time.Millisecond)
	if ok, _, e := setFeature.Call(uintptr(p.h), uintptr(unsafe.Pointer(&q[0])), uintptr(len(q))); ok == 0 {
		return nil, e
	}
	if !read {
		return nil, nil
	}
	time.Sleep(20 * time.Millisecond)
	b := make([]byte, len(q))
	b[0] = q[0]
	if ok, _, e := getFeature.Call(uintptr(p.h), uintptr(unsafe.Pointer(&b[0])), uintptr(len(b))); ok == 0 {
		return nil, e
	}
	return b, nil
}

func (p windowsBoard) transfer(q []byte, match func([]byte) bool) ([]byte, error) {
	return exchangeHIDReport(p.h, q, len(q), match, 900*time.Millisecond, nil)
}

func (p windowsBoard) send(q []byte) error {
	w, e := startHIDIO(p.h, q, true)
	if e != nil {
		return e
	}
	defer w.close()
	if e = waitHIDTransfer(w, time.Now().Add(time.Second)); e != nil {
		return e
	}
	if int(w.n) != len(q) {
		return errors.New("键盘设置发送不完整")
	}
	return nil
}
