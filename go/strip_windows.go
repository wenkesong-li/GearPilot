//go:build gui && windows

package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

const (
	stripReady = 0x8003
	stripTimer = 4
)

var stripWndProc uintptr

type taskbarStrip struct {
	window, detail uintptr
	requests       chan struct{}
	results        chan stripSpace
	rows           []indicatorRow
	space          stripSpace
	layout         stripLayout
	hover, dirty   bool
}

func newStripWindow() uintptr {
	if stripWndProc == 0 {
		stripWndProc = syscall.NewCallback(stripWindowProc)
	}
	instance, _, _ := kernel32.NewProc("GetModuleHandleW").Call(0)
	cursor, _, _ := desktopUser32.NewProc("LoadCursorW").Call(0, 32649)
	name := desktopText("MouseControlBatteryStrip")
	class := desktopWindowClass{WndProc: stripWndProc, Instance: instance, Cursor: cursor, ClassName: uintptr(unsafe.Pointer(name))}
	class.Size = uint32(unsafe.Sizeof(class))
	if r, _, err := desktopUser32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&class))); r == 0 && err != syscall.Errno(1410) {
		return 0
	}
	// WS_EX_NOACTIVATE | WS_EX_TOOLWINDOW | WS_EX_TOPMOST。独立于应用按钮和托盘。
	h, _, _ := desktopUser32.NewProc("CreateWindowExW").Call(0x08000088, uintptr(unsafe.Pointer(name)), 0, 0x80000000, 0, 0, 0, 0, 0, 0, instance, 0)
	return h
}

func (w *desktopWindow) updateStrip(rows []indicatorRow) {
	s := &w.shell.strip
	p := w.shell.prefs
	if !p.StripAll {
		if len(rows) > 0 && rows[0].id == w.shell.monitor.selected {
			rows = rows[:1]
		} else {
			rows = nil
		}
	}
	if !w.shell.ready || p.Strip == "off" || len(rows) == 0 {
		w.stopStrip()
		return
	}
	if s.window == 0 {
		s.window = newStripWindow()
		if s.window == 0 {
			return
		}
		s.requests = make(chan struct{}, 1)
		s.results = make(chan stripSpace, 1)
		go watchStrip(w.hwnd, s.requests, s.results)
		desktopUser32.NewProc("SetTimer").Call(w.hwnd, stripTimer, 1200, 0)
	}
	s.rows = rows
	s.dirty = true
	w.applyStrip()
	w.probeStrip()
}

func (w *desktopWindow) stopStrip() {
	s := &w.shell.strip
	if s.window == 0 {
		return
	}
	desktopUser32.NewProc("KillTimer").Call(w.hwnd, stripTimer)
	close(s.requests)
	for _, h := range []uintptr{s.detail, s.window} {
		if h != 0 {
			desktopUser32.NewProc("DestroyWindow").Call(h)
		}
	}
	*s = taskbarStrip{}
}
func (w *desktopWindow) probeStrip() {
	s := &w.shell.strip
	if s.window == 0 {
		return
	}
	select {
	case s.requests <- struct{}{}:
	default:
	}
}

func showStrip(h uintptr, r stripRect) {
	desktopUser32.NewProc("SetWindowPos").Call(h, ^uintptr(0), uintptr(r.left), uintptr(r.top), uintptr(r.width()), uintptr(r.height()), 0x50)
	desktopUser32.NewProc("InvalidateRect").Call(h, 0, 0)
}

func (w *desktopWindow) applyStrip() {
	s := &w.shell.strip
	if s.window == 0 {
		return
	}
	select {
	case space := <-s.results:
		if space.dpi != s.space.dpi || space.light != s.space.light {
			s.dirty = true
		}
		s.space = space
	default:
	}
	layout := s.space.place(w.shell.prefs.Strip, len(s.rows))
	if layout == s.layout && !s.dirty {
		if layout.columns > 0 {
			// 点击任务栏后 Explorer 可能占据最上层，仅在被任务栏盖住时恢复。
			x, y := layout.box.left+1, layout.box.top+1
			top, _, _ := desktopUser32.NewProc("WindowFromPoint").Call(uintptr(uint32(x)) | uintptr(uint32(y))<<32)
			if top != s.window {
				root, _, _ := desktopUser32.NewProc("GetAncestor").Call(top, 2)
				if root != 0 && root == shellChild(0, "Shell_TrayWnd") {
					showStrip(s.window, layout.box)
				}
			}
		}
		return
	}
	s.dirty = false
	if layout != s.layout {
		s.hideDetail()
	}
	s.layout = layout
	if layout.columns == 0 {
		desktopUser32.NewProc("ShowWindow").Call(s.window, 0)
		return
	}
	showStrip(s.window, layout.box)
	if s.hover {
		s.showDetail()
	}
}

func (s *taskbarStrip) hideDetail() {
	s.hover = false
	if s.detail != 0 {
		desktopUser32.NewProc("ShowWindow").Call(s.detail, 0)
	}
}

func (s *taskbarStrip) showDetail() {
	if s.detail == 0 {
		s.detail = newStripWindow()
	}
	if s.detail == 0 {
		return
	}
	px := s.space.px
	width := px(340)
	screen, _, _ := desktopUser32.NewProc("GetSystemMetrics").Call(0)
	left := max(px(6), min(s.layout.box.right-width, int32(screen)-width-px(6)))
	bottom := s.layout.box.top - px(6)
	showStrip(s.detail, stripRect{left, bottom - px(12+int32(min(len(s.rows), 12))*28), left + width, bottom})
}

func stripWindowProc(hwnd uintptr, msg uint32, wp, lp uintptr) uintptr {
	w := desktopActive
	if w != nil && w.shell.ready {
		s := &w.shell.strip
		if hwnd == s.window || hwnd == s.detail {
			switch msg {
			case 0x14:
				return 1 // WM_ERASEBKGND
			case 0x21:
				return 3 // MA_NOACTIVATE
			case 0x0f:
				s.paint(hwnd)
				return 0
			case 0x200: // WM_MOUSEMOVE
				if hwnd == s.window && !s.hover && s.layout.columns > 0 {
					event := struct {
						size, flags uint32
						window      uintptr
						time        uint32
					}{flags: 2, window: hwnd}
					event.size = uint32(unsafe.Sizeof(event))
					if ok, _, _ := desktopUser32.NewProc("TrackMouseEvent").Call(uintptr(unsafe.Pointer(&event))); ok != 0 {
						s.hover = true
						s.showDetail()
					}
				}
				return 0
			case 0x2a3: // WM_MOUSELEAVE
				s.hideDetail()
				return 0
			case 0x202, 0x205:
				s.hideDetail()
				desktopUser32.NewProc("PostMessageW").Call(w.hwnd, trayMessage, 1, uintptr(msg))
				return 0
			}
		}
	}
	r, _, _ := desktopUser32.NewProc("DefWindowProcW").Call(hwnd, uintptr(msg), wp, lp)
	return r
}

var stripGDI = systemDLL("gdi32.dll")

func stripFill(dc uintptr, box stripRect, color uintptr) {
	brush, _, _ := stripGDI.NewProc("CreateSolidBrush").Call(color)
	desktopUser32.NewProc("FillRect").Call(dc, uintptr(unsafe.Pointer(&box)), brush)
	stripGDI.NewProc("DeleteObject").Call(brush)
}

func stripText(dc uintptr, box stripRect, text string, color, align uintptr) {
	stripGDI.NewProc("SetTextColor").Call(dc, color)
	desktopUser32.NewProc("DrawTextW").Call(dc, uintptr(unsafe.Pointer(desktopText(text))), ^uintptr(0), uintptr(unsafe.Pointer(&box)), 0x8824|align)
}

func (s *taskbarStrip) paint(hwnd uintptr) {
	var paint [12]uintptr
	dc, _, _ := desktopUser32.NewProc("BeginPaint").Call(hwnd, uintptr(unsafe.Pointer(&paint)))
	defer desktopUser32.NewProc("EndPaint").Call(hwnd, uintptr(unsafe.Pointer(&paint)))
	if dc == 0 || s.layout.columns == 0 {
		return
	}
	var rect stripRect
	desktopUser32.NewProc("GetClientRect").Call(hwnd, uintptr(unsafe.Pointer(&rect)))
	bg, fg, green, warn, muted := uintptr(0x242322), uintptr(0xfafafa), uintptr(0xb9df8b), uintptr(0x78aaff), uintptr(0xbababa)
	if s.space.light {
		bg, fg, green, warn, muted = 0xf5f4f3, 0x211f1d, 0x466e00, 0x153bb6, 0x635c57
	}
	stripFill(dc, rect, bg)
	px := s.space.px
	detail := hwnd == s.detail
	fontHeight := px(12)
	if detail {
		fontHeight = px(13)
	}
	font, _, _ := stripGDI.NewProc("CreateFontW").Call(uintptr(-fontHeight), 0, 0, 0, 500, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(desktopText("Microsoft YaHei UI"))))
	if font != 0 {
		defer stripGDI.NewProc("DeleteObject").Call(font)
		old, _, _ := stripGDI.NewProc("SelectObject").Call(dc, font)
		defer stripGDI.NewProc("SelectObject").Call(dc, old)
	}
	stripGDI.NewProc("SetBkMode").Call(dc, 1)
	capacity := s.layout.rows * s.layout.columns
	if detail {
		capacity = 12
	}
	for i, r := range s.rows[:min(len(s.rows), capacity)] {
		name, value := r.short, r.compact()
		width, height := rect.width()/int32(s.layout.columns), rect.height()/int32(s.layout.rows)
		x, y := int32(i/s.layout.rows)*width, int32(i%s.layout.rows)*height
		right := px(37)
		if detail {
			x, y, width, height = px(5), px(6+28*int32(i)), rect.width()-px(10), px(28)
			name, value, right = r.name, r.detail(), px(116)
		}
		color := green
		if r.percent < 0 {
			color = muted
		} else if !r.charging && r.percent <= 20 {
			color = warn
		}
		if i == capacity-1 && len(s.rows) > capacity {
			if capacity > 1 {
				name, value, color = fmt.Sprintf("另有 %d 台", len(s.rows)-i), "", muted
			} else {
				name = fmt.Sprintf("%d 台", len(s.rows))
			}
		}
		stripFill(dc, stripRect{x + px(6), y + height/2 - px(4), x + px(9), y + height/2 + px(4)}, color)
		stripText(dc, stripRect{x + px(14), y, x + width - right - px(7), y + height}, name, fg, 0)
		stripText(dc, stripRect{x + width - right - px(5), y, x + width - px(5), y + height}, value, color, 2)
	}
}
