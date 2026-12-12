//go:build gui && windows

package main

import (
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows/registry"
)

var (
	stripAcc        = systemDLL("oleacc.dll").NewProc("AccessibleObjectFromWindow")
	stripAutomation = systemDLL("oleaut32.dll")
)

func shellChild(parent uintptr, class string) uintptr {
	h, _, _ := desktopUser32.NewProc("FindWindowExW").Call(parent, 0, uintptr(unsafe.Pointer(desktopText(class))), 0)
	return h
}

func shellBounds(hwnd uintptr) stripRect {
	var r stripRect
	if hwnd != 0 {
		desktopUser32.NewProc("GetWindowRect").Call(hwnd, uintptr(unsafe.Pointer(&r)))
	}
	return r
}

// Win64 上以引用传递 24 字节 VARIANT。仅读取外接矩形，不访问窗口标题。
type stripVariant struct {
	kind         uint16
	reserved     [3]uint16
	value, extra uintptr
}

func legacyButtons(list uintptr) []stripRect {
	iid := guid{0x618736e0, 0x3c3d, 0x11cf, [8]byte{0x81, 0x0c, 0, 0xaa, 0, 0x38, 0x9b, 0x71}}
	var acc unsafe.Pointer
	hr, _, _ := stripAcc.Call(list, 0xfffffffc, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&acc)))
	if int32(hr) < 0 || acc == nil {
		return nil
	}
	defer desktopCOM(acc, 2)
	var count int32
	if desktopCOM(acc, 8, uintptr(unsafe.Pointer(&count))) != 0 || count < 1 || count > 512 {
		return nil
	}
	var buttons []stripRect
	for i := 1; i <= int(count); i++ {
		child := stripVariant{kind: 3, value: uintptr(i)}
		var x, y, width, height int32
		if desktopCOM(acc, 22, uintptr(unsafe.Pointer(&x)), uintptr(unsafe.Pointer(&y)), uintptr(unsafe.Pointer(&width)), uintptr(unsafe.Pointer(&height)), uintptr(unsafe.Pointer(&child))) != 0 {
			return nil
		}
		if width > 0 && height > 0 {
			buttons = append(buttons, stripRect{x, y, x + width, y + height})
		}
	}
	return buttons
}

func automationClient() unsafe.Pointer {
	cls := guid{0xff48dba4, 0x60ef, 0x4201, [8]byte{0xaa, 0x87, 0x54, 0x10, 0x3e, 0xef, 0x59, 0x4e}}
	iid := guid{0x30cbe57d, 0xd9d0, 0x452a, [8]byte{0xab, 0x13, 0x7a, 0xc5, 0xac, 0x48, 0x25, 0xee}}
	var uia unsafe.Pointer
	systemDLL("ole32.dll").NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&cls)), 0, 1, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&uia)))
	return uia
}

// Windows 11 的旧任务列表窗口不再对应实际按钮，按 UI Automation 的
// TaskbarFrame 查询子项。序号来自 Windows SDK UIAutomationClient.h。
func modernButtons(client unsafe.Pointer, bar uintptr) []stripRect {
	if client == nil {
		return nil
	}
	var root, condition, frame, all, request, array unsafe.Pointer
	if int32(desktopCOM(client, 6, bar, uintptr(unsafe.Pointer(&root)))) < 0 || root == nil {
		return nil
	}
	defer desktopCOM(root, 2)
	ole := stripAutomation
	id, _, _ := ole.NewProc("SysAllocString").Call(uintptr(unsafe.Pointer(desktopText("TaskbarFrame"))))
	if id == 0 {
		return nil
	}
	defer ole.NewProc("SysFreeString").Call(id)
	value := stripVariant{kind: 8, value: id}
	if int32(desktopCOM(client, 23, 30011, uintptr(unsafe.Pointer(&value)), uintptr(unsafe.Pointer(&condition)))) < 0 || condition == nil {
		return nil
	}
	defer desktopCOM(condition, 2)
	if int32(desktopCOM(root, 5, 4, uintptr(condition), uintptr(unsafe.Pointer(&frame)))) < 0 || frame == nil {
		return nil
	}
	defer desktopCOM(frame, 2)
	if int32(desktopCOM(client, 21, uintptr(unsafe.Pointer(&all)))) < 0 || all == nil {
		return nil
	}
	defer desktopCOM(all, 2)
	if int32(desktopCOM(client, 20, uintptr(unsafe.Pointer(&request)))) < 0 || request == nil {
		return nil
	}
	defer desktopCOM(request, 2)
	if int32(desktopCOM(request, 3, 30001)) < 0 {
		return nil
	}
	if int32(desktopCOM(frame, 8, 2, uintptr(all), uintptr(request), uintptr(unsafe.Pointer(&array)))) < 0 || array == nil {
		return nil
	}
	defer desktopCOM(array, 2)
	var count int32
	if int32(desktopCOM(array, 3, uintptr(unsafe.Pointer(&count)))) < 0 || count < 1 || count > 512 {
		return nil
	}
	var buttons []stripRect
	for i := int32(0); i < count; i++ {
		var el unsafe.Pointer
		if int32(desktopCOM(array, 4, uintptr(i), uintptr(unsafe.Pointer(&el)))) < 0 || el == nil {
			return nil
		}
		var r stripRect
		hr := desktopCOM(el, 75, uintptr(unsafe.Pointer(&r)))
		desktopCOM(el, 2)
		if int32(hr) < 0 {
			return nil
		}
		if r.width() > 0 && r.height() > 0 {
			buttons = append(buttons, r)
		}
	}
	return buttons
}

func visibleBar() (uintptr, stripRect) {
	h := shellChild(0, "Shell_TrayWnd")
	r := shellBounds(h)
	screenW, _, _ := desktopUser32.NewProc("GetSystemMetrics").Call(0)
	screenH, _, _ := desktopUser32.NewProc("GetSystemMetrics").Call(1)
	visible, _, _ := desktopUser32.NewProc("IsWindowVisible").Call(h)
	if visible == 0 || r.height() <= 0 || r.width() < r.height() || r.bottom != int32(screenH) {
		return 0, stripRect{}
	}
	foreground, _, _ := desktopUser32.NewProc("GetForegroundWindow").Call()
	f := shellBounds(foreground)
	if f.left <= 0 && f.top <= 0 && f.right >= int32(screenW) && f.bottom >= int32(screenH) {
		if foreground != shellChild(0, "Progman") && foreground != shellChild(0, "WorkerW") {
			return 0, stripRect{}
		}
	}
	return h, r
}

func measureStrip(client unsafe.Pointer, modern bool) stripSpace {
	h, r := visibleBar()
	if h == 0 {
		return stripSpace{}
	}
	tray := shellBounds(shellChild(h, "TrayNotifyWnd"))
	if !tray.overlaps(r) || tray.width() <= 0 {
		return stripSpace{}
	}
	var buttons []stripRect
	if modern {
		buttons = modernButtons(client, h)
	} else {
		list := h
		for _, class := range []string{"ReBarWindow32", "MSTaskSwWClass", "MSTaskListWClass"} {
			list = shellChild(list, class)
			if list == 0 {
				return stripSpace{}
			}
		}
		buttons = legacyButtons(list)
		band := shellBounds(list)
		if !band.overlaps(r) {
			return stripSpace{}
		}
		r.left = max(r.left, band.left)
		r.right = min(r.right, band.right)
	}
	r.right = min(r.right, tray.left)
	found := false
	for _, button := range buttons {
		if r.overlaps(button) {
			found = true
			break
		}
	}
	if !found {
		return stripSpace{}
	}
	if widget := shellChild(0, "WidgetUsageStrip"); widget != 0 {
		if visible, _, _ := desktopUser32.NewProc("IsWindowVisible").Call(widget); visible != 0 {
			buttons = append(buttons, shellBounds(widget))
		}
	}
	dpi, _, _ := desktopUser32.NewProc("GetDpiForWindow").Call(h)
	s := stripSpace{bar: r, occupied: buttons, dpi: int32(dpi)}
	if k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, registry.QUERY_VALUE); err == nil {
		v, _, _ := k.GetIntegerValue("SystemUsesLightTheme")
		s.light = v == 1
		k.Close()
	}
	return s
}

// 在独立 MTA 线程读取 Explorer。即使 Shell 卡住，也不阻塞窗口、设备读取或退出。
func watchStrip(hwnd uintptr, requests <-chan struct{}, results chan<- stripSpace) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	context, err := beginDesktopDPI()
	if err != nil {
		return
	}
	defer context.Close()
	ole := systemDLL("ole32.dll")
	hr, _, _ := ole.NewProc("CoInitializeEx").Call(0, 0)
	if int32(hr) < 0 {
		return
	}
	defer ole.NewProc("CoUninitialize").Call()
	var version [71]uint32
	version[0] = uint32(unsafe.Sizeof(version))
	systemDLL("ntdll.dll").NewProc("RtlGetVersion").Call(uintptr(unsafe.Pointer(&version)))
	modern := version[3] >= 22000
	var client unsafe.Pointer
	if modern {
		client = automationClient()
		if client != nil {
			defer desktopCOM(client, 2)
		}
	}
	for range requests {
		space := measureStrip(client, modern)
		select {
		case results <- space:
			desktopUser32.NewProc("PostMessageW").Call(hwnd, stripReady, 0, 0)
		default:
		}
	}
}
