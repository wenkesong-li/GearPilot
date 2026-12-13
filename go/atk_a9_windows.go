package main

import (
	"syscall"
	"time"
	"unsafe"
)

var hidSetOutputReport = hidDLL.NewProc("HidD_SetOutputReport")

func sendATKControl(h syscall.Handle, q []byte) error {
	r, _, e := hidSetOutputReport.Call(uintptr(h), uintptr(unsafe.Pointer(&q[0])), uintptr(len(q)))
	if r == 0 {
		return windowsError("ATK HID 输出报告失败", e)
	}
	return nil
}

func (g *extraGroup) probeA9HID(h syscall.Handle) device {
	// The 1278 receiver accepts SET_REPORT on FF02 even when interrupt OUT is refused.
	useControl := g.key.pid == 0x1278
	read := func(q []byte, match func([]byte) bool) ([]byte, error) {
		if !a9Allowed(q, false) {
			return nil, errUnsupported
		}
		if !useControl {
			b, err := exchangeHIDReport(h, q, 17, match, 800*time.Millisecond, nil)
			if err == nil {
				return b, nil
			}
		}
		b, err := readHIDResponse(h, 17, match, 900*time.Millisecond, nil, func(time.Time) error { return sendATKControl(h, q) })
		if err == nil {
			useControl = true
		}
		return b, err
	}
	write := func(q []byte) error {
		if !extraMatches(h, g.key) || !a9Allowed(q, true) {
			return errUnsupported
		}
		if useControl {
			return sendATKControl(h, q)
		}
		return sendCompXReport(h, q)
	}
	return probeA9(g.id, g.key, g.profile, read, write, func() error { return syscall.CloseHandle(h) })
}
