//go:build windows

package main

import (
	"errors"
	"fmt"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

type cherryGroup struct {
	id    string
	pid   uint16
	paths []string
}

func cherryPowerLayout(pid uint16, caps hidCaps, input, output bool) bool {
	return cherryKeyboards[pid] != "" && caps.UsagePage == 0xff1c && caps.Usage == 0x92 &&
		caps.InputLength == 64 && caps.OutputLength == 64 && input && output
}

func cherryPowerInterface(h syscall.Handle, pid uint16) bool {
	if !extraMatches(h, usbID{cherryVID, pid}) {
		return false
	}
	if pid == 0x01db && !strings.EqualFold(hidProductName(h), "MX8.3 Dongle") {
		return false
	}
	prep, caps, err := extraCaps(h)
	if err != nil {
		return false
	}
	defer freePreparsed.Call(prep)
	if !cherryPowerLayout(pid, caps, true, true) {
		return false
	}
	in, e1 := hidHasReportID(prep, caps, 0, 4)
	out, e2 := hidHasReportID(prep, caps, 1, 4)
	return e1 == nil && e2 == nil && in && out
}

// 复合接收器会暴露多个集合。仅以零访问权限查看描述符，用物理父设备去重。
// 不打开标准键盘集合的输入流，不读取任何按键。
func inspectCherryHID(info uintptr, d *deviceInfoData, path string, groups map[string]*cherryGroup) {
	_, tail, ok := strings.Cut(strings.ToLower(path), "#vid_046a&pid_")
	if !ok || len(tail) < 5 || tail[4] != '&' {
		return
	}
	var pid uint16
	if _, err := fmt.Sscanf(tail[:4], "%04x", &pid); err != nil || cherryKeyboards[pid] == "" {
		return
	}
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return
	}
	h, err := syscall.CreateFile(p, 0, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil, syscall.OPEN_EXISTING, 0, 0)
	if err != nil {
		return
	}
	defer syscall.CloseHandle(h)
	if !extraMatches(h, usbID{cherryVID, pid}) {
		return
	}
	id := usbPhysicalID(info, d, path, cherryVID, pid)
	if strings.EqualFold(id, path) {
		return
	}
	g := groups[id]
	if g == nil {
		g = &cherryGroup{id: id, pid: pid}
		groups[id] = g
	}
	if g.pid == pid && cherryPowerInterface(h, pid) {
		g.paths = append(g.paths, path)
	}
}

func (g *cherryGroup) readPower() (reading, error) {
	h, err := g.open()
	if err != nil {
		return reading{}, err
	}
	defer syscall.CloseHandle(h)
	return cherryPower(h)
}

// 每次操作重新核对设备、用途、报告长度和报告 ID。
func (g *cherryGroup) open() (syscall.Handle, error) {
	if len(g.paths) != 1 {
		return 0, errors.New("未找到唯一的键盘接口，请检查接收器")
	}
	p, err := syscall.UTF16PtrFromString(g.paths[0])
	if err != nil {
		return 0, err
	}
	h, err := syscall.CreateFile(p, syscall.GENERIC_READ|syscall.GENERIC_WRITE, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil, syscall.OPEN_EXISTING, syscall.FILE_FLAG_OVERLAPPED, 0)
	if err != nil {
		return 0, windowsError("无法打开键盘接口，请确认接收器已连接且未被其他程序独占", err)
	}
	if !cherryPowerInterface(h, g.pid) {
		syscall.CloseHandle(h)
		return 0, errors.New("键盘接口已变化，请刷新设备")
	}
	return h, nil
}

func cherryPower(h syscall.Handle) (reading, error) {
	request := cherryPowerRequest()
	reply, err := exchangeHIDReport(h, request[:], len(request), isCherryPowerReply, 1600*time.Millisecond, nil)
	if err != nil {
		return reading{}, errors.New("键盘未响应，请唤醒键盘或检查接收器")
	}
	return parseCherryPower(reply)
}

func (g *cherryGroup) manage(c keyboardCommand) (keyboardState, error) {
	if g.pid != mx83PID || !c.valid() {
		return keyboardState{}, errors.New("不支持的键盘请求")
	}
	h, err := g.open()
	if err != nil {
		return keyboardState{}, err
	}
	defer syscall.CloseHandle(h)
	var a hidAttributes
	a.Size = uint32(unsafe.Sizeof(a))
	ok, _, _ := getHIDAttributes.Call(uintptr(h), uintptr(unsafe.Pointer(&a)))
	if ok == 0 || a.Version != mx83Firmware || a.Vendor != cherryVID || a.Product != mx83PID {
		return keyboardState{}, errors.New("尚未核对这个接收器版本，请使用 CHERRY Utility")
	}
	if _, err = cherryPower(h); err != nil {
		return keyboardState{}, err
	}
	x := mxTransport(func(q [64]byte) ([]byte, error) {
		return exchangeHIDReport(h, q[:], 64, func(r []byte) bool {
			return mxMatches(q, r)
		}, 1600*time.Millisecond, nil)
	})
	return x.manage(c)
}
