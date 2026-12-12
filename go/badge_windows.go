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

// 3 × 5 字形，保证缩到 16 像素后仍能辨认三位数。
var digits = [10][5]byte{
	{7, 5, 5, 5, 7}, {2, 6, 2, 2, 7}, {7, 1, 7, 4, 7}, {7, 1, 7, 1, 7}, {5, 5, 7, 1, 1},
	{7, 4, 7, 1, 7}, {7, 4, 7, 5, 7}, {7, 1, 1, 1, 1}, {7, 5, 7, 5, 7}, {7, 5, 7, 1, 7},
}

func numberIcon(value int, charging bool) uintptr {
	if value < 0 || value > 100 {
		return 0
	}
	bg := color.RGBA{30, 81, 198, 255}
	if charging {
		bg = color.RGBA{0, 113, 83, 255}
	} else if value <= 20 {
		bg = color.RGBA{181, 54, 25, 255}
	}
	im := image.NewRGBA(image.Rect(0, 0, 32, 32))
	draw.Draw(im, im.Bounds(), image.NewUniform(bg), image.Point{}, draw.Src)
	label := strconv.Itoa(value)
	width := 4
	if len(label) == 3 {
		width = 2
	}
	start := (32 - (4*len(label)-1)*width) / 2
	for i, ch := range label {
		for y, row := range digits[ch-'0'] {
			for x := 0; x < 3; x++ {
				if row&(4>>x) == 0 {
					continue
				}
				left := start + (4*i+x)*width
				draw.Draw(im, image.Rect(left, 6+y*4, left+width, 10+y*4), image.White, image.Point{}, draw.Src)
			}
		}
	}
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
			if s.prefs.Badge || s.prefs.TrayNumber {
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
	if s.monitor.shouldWarn(d, s.prefs.Threshold) {
		n.Flags |= 16
		n.InfoFlags = 2
		copy(n.Title[:], syscall.StringToUTF16("鼠标电量低"))
		copy(n.Info[:255], syscall.StringToUTF16(tip+"，请及时充电。"))
	}
	if !s.added || !w.notify(1, &n) {
		s.added = w.notify(0, &n)
	}
	badge := uintptr(0)
	if s.prefs.Badge {
		badge = s.number
	}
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
	if int32(desktopCOM(s.taskbar, 18, w.hwnd, icon, uintptr(unsafe.Pointer(desktopText(description))))) < 0 {
		desktopCOM(s.taskbar, 2)
		s.taskbar = nil
	}
}
