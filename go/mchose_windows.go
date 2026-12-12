//go:build windows

package main

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// 此传输仅适用于已验证描述符的单个物理设备 collection。
// 复用现有 OVERLAPPED 的固定缓冲区、取消和句柄回收逻辑。
type mchoseWindows struct {
	mu         sync.Mutex
	handle     syscall.Handle
	closed     bool
	flushInput func(syscall.Handle) error
}

func (t *mchoseWindows) Close() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return nil
	}
	t.closed = true
	return syscall.CloseHandle(t.handle)
}
func waitHIDTransfer(p *hidPending, deadline time.Time) error {
	if p.complete {
		return nil
	}
	ms := deadlineMillis(deadline)
	if ms == 0 {
		return errors.New("HID 读取超时，设备可能休眠或离线")
	}
	r, e := syscall.WaitForSingleObject(p.ov.HEvent, ms)
	if e != nil {
		return windowsError("等待 HID 响应", e)
	}
	if r == syscall.WAIT_TIMEOUT {
		return errors.New("HID 读取超时，设备可能休眠或离线")
	}
	if r != 0 {
		return fmt.Errorf("等待 HID 响应状态异常 %d", r)
	}
	return p.finish(false)
}
func (t *mchoseWindows) Exchange(q []byte, match func([]byte) bool, timeout time.Duration) ([]byte, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return nil, errors.New("迈从通道已关闭")
	}
	if !mchoseWireRequest(q) || match == nil || timeout <= 0 || timeout > 3*time.Second {
		return nil, errors.New("迈从传输只允许已适配的只读请求")
	}
	return exchangeHIDReport(t.handle, q, 64, match, timeout, t.flushInput)
}

func exchangeHIDReport(h syscall.Handle, q []byte, inputLength int, match func([]byte) bool, timeout time.Duration, flush func(syscall.Handle) error) ([]byte, error) {
	send := func(deadline time.Time) error {
		write, e := startHIDIO(h, append([]byte(nil), q...), true)
		if e != nil {
			return e
		}
		defer write.close()
		if e = waitHIDTransfer(write, deadline); e != nil {
			return e
		}
		if int(write.n) != len(q) {
			return errors.New("HID 读取指令发送不完整")
		}
		return nil
	}
	return readHIDResponse(h, inputLength, match, timeout, flush, send)
}

func readHIDResponse(h syscall.Handle, inputLength int, match func([]byte) bool, timeout time.Duration, flush func(syscall.Handle) error, send func(time.Time) error) ([]byte, error) {
	deadline := time.Now().Add(timeout)
	if flush == nil {
		flush = flushWindowsHIDInput
	}
	if e := flush(h); e != nil {
		return nil, e
	}
	read, e := startHIDIO(h, make([]byte, inputLength), false)
	if e != nil {
		return nil, e
	}
	defer func() { read.close() }()
	if e = send(deadline); e != nil {
		return nil, e
	}
	for {
		if e = waitHIDTransfer(read, deadline); e != nil {
			return nil, e
		}
		if int(read.n) > inputLength {
			return nil, fmt.Errorf("%w：HID 输入长度越界", errFrame)
		}
		b := read.buf[:read.n]
		if match(b) {
			return append([]byte(nil), b...), nil
		}
		read.close()
		if deadlineMillis(deadline) == 0 {
			return nil, errors.New("HID 读取超时")
		}
		read, e = startHIDIO(h, make([]byte, inputLength), false)
		if e != nil {
			return nil, e
		}
	}
}

func usbPhysicalID(info uintptr, d *deviceInfoData, path string, vid, pid uint16) string {
	node := d.DevInst
	for depth := 0; depth < 32; depth++ {
		id, e := nodeID(node)
		if e != nil {
			break
		}
		lower := strings.ToLower(id)
		parts := strings.Split(lower, `\`)
		if len(parts) == 3 && parts[0] == "usb" && parts[1] == fmt.Sprintf("vid_%04x&pid_%04x", vid, pid) {
			return lower
		}
		var parent uint32
		r, _, _ := getParent.Call(uintptr(unsafe.Pointer(&parent)), uintptr(node), 0)
		if r != 0 {
			break
		}
		node = parent
	}
	if id := hidContainerID(info, d); id != "" {
		return fmt.Sprintf("hid:%04x:", vid) + id
	}
	return strings.ToLower(path)
}
func hidHasReportID(prep uintptr, caps hidCaps, kind uintptr, id byte) (bool, error) {
	values, buttons := caps.Counts[2+3*kind], caps.Counts[1+3*kind]
	var errs []error
	for _, item := range []struct {
		count uint16
		proc  *syscall.LazyProc
	}{{values, getHIDValueCaps}, {buttons, getHIDButtonCaps}} {
		if item.count == 0 {
			continue
		}
		if item.count > 256 {
			errs = append(errs, fmt.Errorf("%w：HID 能力记录数量 %d 超出上限", errFrame, item.count))
			continue
		}
		records := make([][72]byte, item.count)
		count := item.count
		r, _, _ := item.proc.Call(kind, uintptr(unsafe.Pointer(&records[0])), uintptr(unsafe.Pointer(&count)), prep)
		if r != 0x00110000 {
			errs = append(errs, fmt.Errorf("%s(type=%d) NTSTATUS 0x%08X", item.proc.Name, kind, uint32(r)))
			continue
		}
		if count > item.count {
			errs = append(errs, fmt.Errorf("%w：HID 能力返回数量越界", errFrame))
			continue
		}
		for _, record := range records[:count] {
			if record[2] == id {
				return true, nil
			}
		}
	}
	return false, errors.Join(errs...)
}
func inspectMchoseHID(info uintptr, d *deviceInfoData, path string, groups map[string]*mchoseHIDGroup) {
	p, e := syscall.UTF16PtrFromString(path)
	if e != nil {
		return
	}
	h, e := syscall.CreateFile(p, 0, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil, syscall.OPEN_EXISTING, 0, 0)
	if e != nil {
		return
	}
	defer syscall.CloseHandle(h)
	a := hidAttributes{}
	a.Size = uint32(unsafe.Sizeof(a))
	r, _, _ := getHIDAttributes.Call(uintptr(h), uintptr(unsafe.Pointer(&a)))
	if r == 0 || !mchoseUSBSupported(a.Vendor, a.Product) {
		return
	}
	id := usbPhysicalID(info, d, path, a.Vendor, a.Product)
	g := groups[id]
	if g == nil {
		g = &mchoseHIDGroup{id: id, pid: a.Product}
		groups[id] = g
	}
	if mchoseReceiver(g.pid) && strings.EqualFold(hidProductName(h), "MCHOSE A7 V3 Ultra+") {
		g.a7UltraPlus = true
	}
	var prep uintptr
	if r, _, e := getPreparsed.Call(uintptr(h), uintptr(unsafe.Pointer(&prep))); r == 0 || prep == 0 {
		g.descriptorErr = errors.Join(g.descriptorErr, fmt.Errorf("HidD_GetPreparsedData：%w", e))
		return
	}
	defer freePreparsed.Call(prep)
	var caps hidCaps
	if r, _, _ := getCaps.Call(prep, uintptr(unsafe.Pointer(&caps))); r != 0x00110000 {
		g.descriptorErr = errors.Join(g.descriptorErr, fmt.Errorf("HidP_GetCaps NTSTATUS 0x%08X", uint32(r)))
		return
	}
	if !mchoseCollectionCompatible(a.Vendor, a.Product, caps.UsagePage, int(caps.InputLength), int(caps.OutputLength), true, true) {
		return
	}
	inputID, inputErr := hidHasReportID(prep, caps, 0, 0x4d)
	outputID, outputErr := hidHasReportID(prep, caps, 1, 0x4d)
	if !inputID || !outputID {
		g.descriptorErr = errors.Join(g.descriptorErr, inputErr, outputErr)
		return
	}
	g.candidates = append(g.candidates, mchoseHIDCandidate{path, caps.UsagePage})
}
func discoverMchoseDevices(groups map[string]*mchoseHIDGroup) []device {
	var result []device
	for _, g := range groups {
		d := mchoseGroupIdentification(g)
		if len(g.candidates) > 4 {
			d = mchoseIdentification(g.id, g.pid, "迈从控制通道数量超过安全上限", true)
		} else {
			sort.Slice(g.candidates, func(i, j int) bool {
				if g.candidates[i].page != g.candidates[j].page {
					return g.candidates[i].page < g.candidates[j].page
				}
				return g.candidates[i].path < g.candidates[j].path
			})
			for _, c := range g.candidates {
				p, err := syscall.UTF16PtrFromString(c.path)
				if err != nil {
					continue
				}
				h, err := syscall.CreateFile(p, syscall.GENERIC_READ|syscall.GENERIC_WRITE, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil, syscall.OPEN_EXISTING, syscall.FILE_FLAG_OVERLAPPED, 0)
				if err != nil {
					d = mchoseIdentification(g.id, g.pid, windowsError("打开迈从控制通道", err).Error(), true)
					continue
				}
				d = probeMchoseDevice(g.id, g.pid, &mchoseWindows{handle: h})
				if m, ok := d.Backend.(*mchoseMouse); ok && g.a7UltraPlus && m.reportedPID == 0x4026 {
					m.model = mchoseModels[0x4033]
					d.Info.Name, m.Name = m.model.Name, m.model.Name
				}
				if d.Backend != nil {
					break
				}
			}
		}
		result = append(result, d)
	}
	return result
}
