//go:build windows

package main

import (
	"fmt"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

func steelDescriptor(h syscall.Handle, path string) (uint16, hidCaps, bool) {
	var a hidAttributes
	var caps hidCaps
	a.Size = uint32(unsafe.Sizeof(a))
	if r, _, _ := getHIDAttributes.Call(uintptr(h), uintptr(unsafe.Pointer(&a))); r == 0 || a.Vendor != steelVID {
		return 0, caps, false
	}
	m, ok := steelModels[a.Product]
	if !ok || !strings.Contains(strings.ToLower(path), fmt.Sprintf("vid_1038&pid_%04x&", a.Product)) || !hasUSBInterface(path, fmt.Sprintf("mi_%02x", m.mi)) {
		return 0, caps, false
	}
	var prep uintptr
	if r, _, _ := getPreparsed.Call(uintptr(h), uintptr(unsafe.Pointer(&prep))); r == 0 || prep == 0 {
		return 0, caps, false
	}
	defer freePreparsed.Call(prep)
	if r, _, _ := getCaps.Call(prep, uintptr(unsafe.Pointer(&caps))); r != 0x00110000 {
		return 0, caps, false
	}
	n := len(steelQuery(a.Product))
	if caps.UsagePage < 0xff00 || int(caps.InputLength) < n+2 || caps.InputLength > 513 || int(caps.OutputLength) < n+1 || caps.OutputLength > 513 {
		return 0, caps, false
	}
	accept := func(id byte) bool { return true }
	for _, output := range []bool{false, true} {
		ids := hidReportIDs(prep, caps, output, accept)
		if len(ids) != 1 || !ids[0] {
			return 0, caps, false
		}
	}
	return a.Product, caps, true
}

func inspectSteelHID(info uintptr, d *deviceInfoData, path string, groups map[string]device) {
	p, e := syscall.UTF16PtrFromString(path)
	if e != nil {
		return
	}
	h, e := syscall.CreateFile(p, 0, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil, syscall.OPEN_EXISTING, 0, 0)
	if e != nil {
		return
	}
	defer syscall.CloseHandle(h)
	pid, _, ok := steelDescriptor(h, path)
	if !ok {
		return
	}
	id := usbPhysicalID(info, d, path, steelVID, pid)
	m := steelModels[pid]
	if old, exists := groups[id]; exists {
		old.Backend = nil
		old.AccessError = fmt.Errorf("赛睿控制通道不唯一，已跳过查询")
		groups[id] = old
		return
	}
	groups[id] = device{ID: id, VID: steelVID, PID: pid, Info: modelInfo{Name: m.name, Connection: m.connection, Kind: "鼠标", Battery: true},
		Backend: steelBackend{read: func() (reading, error) { return readSteelHID(path, pid) }}}
}

func readSteelHID(path string, pid uint16) (reading, error) {
	p, e := syscall.UTF16PtrFromString(path)
	if e != nil {
		return reading{}, e
	}
	h, e := syscall.CreateFile(p, syscall.GENERIC_READ|syscall.GENERIC_WRITE, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil, syscall.OPEN_EXISTING, syscall.FILE_FLAG_OVERLAPPED, 0)
	if e != nil {
		return reading{}, windowsError("打开赛睿控制通道", e)
	}
	defer syscall.CloseHandle(h)
	actual, caps, ok := steelDescriptor(h, path)
	if !ok || pid != actual {
		return reading{}, errUnsupported
	}
	if e = flushWindowsHIDInput(h); e != nil {
		return reading{}, e
	}
	deadline := time.Now().Add(250 * time.Millisecond)
	input, e := startHIDIO(h, make([]byte, caps.InputLength), false)
	if e != nil {
		return reading{}, e
	}
	defer input.close()
	// Windows HID 的第一个字节保留给报告 ID。
	buf := make([]byte, caps.OutputLength)
	copy(buf[1:], steelQuery(pid))
	output, e := startHIDIO(h, buf, true)
	if e != nil {
		return reading{}, e
	}
	defer output.close()
	if e = waitHIDTransfer(output, deadline); e != nil {
		return reading{}, e
	}
	if int(output.n) != len(buf) {
		return reading{}, errFrame
	}
	if e = waitHIDTransfer(input, deadline); e != nil {
		return reading{}, e
	}
	if input.n < 1 || int(input.n) > len(input.buf) || input.buf[0] != 0 {
		return reading{}, errFrame
	}
	return steelBattery(pid, input.buf[1:input.n])
}
