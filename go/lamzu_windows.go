//go:build windows

package main

import (
	"strings"
	"syscall"
	"unsafe"
)

// 共享 VID 必须再核对 HID 品牌。初代 Atlantis OG 由收发两端核对完整产品名。
func (g *extraGroup) matchesLamzu(h syscall.Handle) bool {
	model, ok := lamzuMice[g.key]
	if !ok || g.profile.vendor != "lamzu" || model.protocol != g.profile.protocol || !extraMatches(h, g.key) {
		return false
	}
	if model.protocol == compXSplit {
		return g.matchesSplitBrand(h)
	}
	brand := func(s string) bool {
		name := strings.ToUpper(strings.TrimSpace(s))
		return name == "LAMZU" || strings.HasPrefix(name, "LAMZU ") || strings.HasPrefix(name, "LAMZU-")
	}
	return brand(hidProductName(h)) || brand(hidString(h, getManufacturer))
}

func (g *extraGroup) retainLamzu(h syscall.Handle, m *lamzuMouse) bool {
	if !g.matchesLamzu(h) {
		return false
	}
	return m.enableControls(func(q []byte) error {
		if !g.matchesLamzu(h) || !m.validWrite(q) {
			return errUnsupported
		}
		if g.profile.protocol == compX {
			return sendCompXReport(h, q)
		}
		if r, _, e := setFeature.Call(uintptr(h), uintptr(unsafe.Pointer(&q[0])), uintptr(len(q))); r == 0 {
			return windowsError("LAMZU 设置失败", e)
		}
		return nil
	}, func() error { return syscall.CloseHandle(h) })
}
