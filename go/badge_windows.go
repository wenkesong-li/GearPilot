//go:build gui && windows

package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"strconv"
	"syscall"
	"unsafe"
)

type notifyData struct {
	Size               uint32
	Window             uintptr
	ID, Flags, Message uint32
	Icon               uintptr
	Tip                [128]uint16
	State, Mask        uint32
	Info               [256]uint16
	Timeout            uint32
	Title              [64]uint16
	InfoFlags          uint32
	GUID               guid
	Balloon            uintptr
}

func (w *desktopWindow) notify(action uintptr, n *notifyData) bool {
	n.Size = uint32(unsafe.Sizeof(*n))
	n.Window = w.hwnd
	n.ID = 1
	r, _, _ := systemDLL("shell32.dll").NewProc("Shell_NotifyIconW").Call(action, uintptr(unsafe.Pointer(n)))
	return r != 0
}

// 使用系统字体绘制透明数字，底部细线表示剩余比例。
func numberIcon(value int, charging bool) uintptr {
	if value < 0 || value > 100 {
		return 0
	}
	const size = 64
	gdi := systemDLL("gdi32.dll")
	dc, _, _ := gdi.NewProc("CreateCompatibleDC").Call(0)
	if dc == 0 {
		return 0
	}
	defer gdi.NewProc("DeleteDC").Call(dc)
	// 32 位自上而下的 BGRA 位图。
	header := [10]int32{40, size, -size, 1 | (32 << 16)}
	var ptr unsafe.Pointer
	bmp, _, _ := gdi.NewProc("CreateDIBSection").Call(dc, uintptr(unsafe.Pointer(&header)), 0, uintptr(unsafe.Pointer(&ptr)), 0, 0)
	if bmp == 0 {
		return 0
	}
	defer gdi.NewProc("DeleteObject").Call(bmp)
	prev, _, _ := gdi.NewProc("SelectObject").Call(dc, bmp)
	defer gdi.NewProc("SelectObject").Call(dc, prev)
	height := int32(-51)
	if value == 100 {
		height = -35
	}
	font, _, _ := gdi.NewProc("CreateFontW").Call(uintptr(height), 0, 0, 0, 700, 0, 0, 0, 1, 0, 0, 4, 0, uintptr(unsafe.Pointer(desktopText("Segoe UI"))))
	if font == 0 {
		return 0
	}
	defer gdi.NewProc("DeleteObject").Call(font)
	oldFont, _, _ := gdi.NewProc("SelectObject").Call(dc, font)
	defer gdi.NewProc("SelectObject").Call(dc, oldFont)
	gdi.NewProc("SetTextColor").Call(dc, 0xffffff)
	gdi.NewProc("SetBkColor").Call(dc, 0)
	bounds := [4]int32{0, 0, size, 51}
	label := strconv.Itoa(value)
	desktopUser32.NewProc("DrawTextW").Call(dc, uintptr(unsafe.Pointer(desktopText(label))), uintptr(len(label)), uintptr(unsafe.Pointer(&bounds)), 0x25)
	gdi.NewProc("GdiFlush").Call()
	pixels := unsafe.Slice((*byte)(ptr), size*size*4)
	mask := image.NewAlpha(image.Rect(0, 0, size, size))
	for i := range mask.Pix {
		mask.Pix[i] = pixels[i*4]
	}
	im := image.NewRGBA(mask.Bounds())
	// 浅色任务栏上也保留字形轮廓。
	for y := -2; y <= 2; y++ {
		for x := -2; x <= 2; x++ {
			draw.DrawMask(im, im.Bounds(), image.Black, image.Point{}, mask, image.Pt(x, y), draw.Over)
		}
	}
	draw.DrawMask(im, im.Bounds(), image.White, image.Point{}, mask, image.Point{}, draw.Over)
	accent := color.RGBA{151, 226, 192, 255}
	if charging {
		accent = color.RGBA{81, 227, 119, 255}
	} else if value <= 20 {
		accent = color.RGBA{255, 126, 69, 255}
	}
	draw.Draw(im, image.Rect(2, 52, 62, 62), image.NewUniform(color.RGBA{61, 61, 64, 255}), image.Point{}, draw.Src)
	draw.Draw(im, image.Rect(3, 53, 3+58*value/100, 61), image.NewUniform(accent), image.Point{}, draw.Src)
	var buf bytes.Buffer
	if png.Encode(&buf, im) != nil {
		return 0
	}
	icon, _, _ := desktopUser32.NewProc("CreateIconFromResourceEx").Call(uintptr(unsafe.Pointer(&buf.Bytes()[0])), uintptr(buf.Len()), 1, 0x30000, 32, 32, 0)
	return icon
}
func (w *desktopWindow) renderBattery() {
	s := &w.shell
	d := s.monitor.current()
	b := d.Battery
	tip := "鼠标工具 · 未连接"
	old := s.number
	s.number = 0
	if d.ID != "" {
		detail := "电量未知"
		if b.Level != "" {
			detail = b.Level
		}
		if d.Status == "online" && b.Percent != nil {
			charging := b.Charging != nil && *b.Charging
			detail = fmt.Sprintf("%d%%", *b.Percent)
			if charging {
				detail += " · 充电中"
			}
			if (s.prefs.Taskbar && s.prefs.Badge) || (s.prefs.Tray && s.prefs.TrayNumber) {
				s.number = numberIcon(*b.Percent, charging)
			}
		} else if d.Status == "unavailable" {
			detail = "设备不可用"
		}
		tip = detail + " · " + d.Name
	}
	n := notifyData{Icon: s.icon, Flags: 7, Message: trayMessage}
	if s.prefs.TrayNumber && s.number != 0 {
		n.Icon = s.number
	}
	copy(n.Tip[:127], syscall.StringToUTF16(tip))
	if s.prefs.Tray && s.monitor.shouldWarn(d, s.prefs.Threshold) {
		n.Flags |= 16
		n.InfoFlags = 2
		copy(n.Title[:], syscall.StringToUTF16("鼠标电量低"))
		copy(n.Info[:255], syscall.StringToUTF16(tip+"，请及时充电。"))
	}
	if !s.prefs.Tray {
		if s.added {
			w.notify(2, &notifyData{})
		}
		s.added = false
	} else if !s.added || !w.notify(1, &n) {
		s.added = w.notify(0, &n)
	}
	badge := uintptr(0)
	if s.prefs.Taskbar && s.prefs.Badge {
		badge = s.number
	}
	title := "Mouse Control"
	if d.Status == "online" && b.Percent != nil && s.prefs.Taskbar && s.prefs.Progress {
		title = fmt.Sprintf("%d%% · Mouse Control", *b.Percent)
	}
	desktopUser32.NewProc("SetWindowTextW").Call(w.hwnd, uintptr(unsafe.Pointer(desktopText(title))))
	w.overlay(badge, tip)
	if old != 0 {
		desktopUser32.NewProc("DestroyIcon").Call(old)
	}
}

func (w *desktopWindow) overlay(icon uintptr, description string) {
	s := &w.shell
	// CLSID_TaskbarList / IID_ITaskbarList3
	if s.taskbar == nil {
		cls := guid{0x56fdf344, 0xfd6d, 0x11d0, [8]byte{0x95, 0x8a, 0, 0x60, 0x97, 0xc9, 0xa0, 0x90}}
		iid := guid{0xea1afb91, 0x9e28, 0x4b86, [8]byte{0x90, 0xe9, 0x9e, 0x9f, 0x8a, 0x5e, 0xef, 0xaf}}
		var task unsafe.Pointer
		hr, _, _ := systemDLL("ole32.dll").NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&cls)), 0, 1, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&task)))
		if int32(hr) < 0 || task == nil {
			return
		}
		if int32(desktopCOM(task, 3)) < 0 {
			desktopCOM(task, 2)
			return
		}
		s.taskbar = task
	}
	// ITaskbarList.AddTab / DeleteTab。通知区不可用时不能移除最后的窗口入口。
	hide := !s.prefs.Taskbar && s.added
	if hide != s.removed {
		slot := uintptr(4)
		if hide {
			slot = 5
		}
		if int32(desktopCOM(s.taskbar, slot, w.hwnd)) >= 0 {
			s.removed = hide
		}
	}
	if hide {
		return
	}
	// ITaskbarList3 的进度条与数字角标可以独立启用。
	d := s.monitor.current()
	level := d.Battery.Percent
	state := uintptr(0)
	if s.prefs.Progress && d.Status == "online" && level != nil && *level >= 0 && *level <= 100 {
		state = 2
		if d.Battery.Charging == nil || !*d.Battery.Charging {
			if *level <= 10 {
				state = 4
			} else if *level <= 20 {
				state = 8
			}
		}
	}
	desktopCOM(s.taskbar, 10, w.hwnd, state)
	if state != 0 {
		desktopCOM(s.taskbar, 9, w.hwnd, uintptr(*level), 100)
	}
	if int32(desktopCOM(s.taskbar, 18, w.hwnd, icon, uintptr(unsafe.Pointer(desktopText(description))))) < 0 {
		desktopCOM(s.taskbar, 2)
		s.taskbar = nil
	}
}
