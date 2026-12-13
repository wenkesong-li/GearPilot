//go:build windows

package main

import "testing"

func TestExtraDispatch(t *testing.T) {
	if realtekMouse("G3 Mouse") != "" || realtekMouse("G3 Mouse 8K") != "MCHOSE G3 Ultra 8K" || realtekMouse("A5 ultra") != "MCHOSE A5 Ultra" {
		t.Fatal("共享 Realtek PID 产品名处理错误")
	}
	for path, want := range map[string]bool{
		"hid#vid_373b&pid_1085&mi_01&col05": true,
		"hid#vid_373b&pid_10c9&mi_01":       true,
		"hid#vid_3554&pid_f58e&mi_01":       true,
		"hid#vid_5253&pid_1021&mi_02&col02": true,
		"hid#vid_3837&pid_100b&mi_02":       true,
		"hid#vid_3837&pid_1018&mi_02":       false,
		"hid#vid_1532&pid_00c1&mi_00":       false,
		"hid#vid_1532&pid_eeff&mi_00":       true,
		"hid#vid_046d&pid_c54d&mi_00":       false,
		"hid#vid_391d&pid_1a3e&mi_02":       true,
		"hid#vid_1038&pid_1234":             false,
		"hid#vid_5253&pid":                  false,
	} {
		if _, ok := extraPathID(path); ok != want {
			t.Errorf("%s %v", path, ok)
		}
	}
	if extraProductVendor(0x1532, "Razer BlackWidow V4") != "" || extraProductVendor(0x1532, "Razer Viper V5") != "razer" || extraProductVendor(0x3837, "MCHOSE K75") != "" {
		t.Fatal("识别错误")
	}
	for key, p := range extraMice {
		if p.vendor == "" || mouseReports[p.protocol].size == 0 || mchoseUSBSupported(key.vid, key.pid) {
			t.Fatalf("协议冲突 %04x", key)
		}
	}
}

func TestExtraDescriptorGuard(t *testing.T) {
	for pid, name := range loadATKPowerNames() {
		k := usbID{0x373b, pid}
		p := extraMice[k]
		if p.name != name || p.protocol != compX || powerModels[k].name != "" || a9Compx(k) || r1PowerDevice(k) {
			t.Fatalf("新型号与已有设备接口冲突 %04x %s", pid, name)
		}
	}
	if powerModels[usbID{0x362d, 0xd028}].protocol != sonixPower || powerModels[usbID{0x3434, 0xd028}].protocol != keychronRaw {
		t.Fatal("共用 PID 的接收器必须按 VID 区分")
	}
	k := usbID{0x19f5, 0xa011}
	n := hidCaps{UsagePage: 1, Usage: 0, InputLength: 65, OutputLength: 65}
	hasNuPhy := func(kind uintptr, report byte) bool { return kind <= 1 && report == 0 }
	if _, ok := matchPowerLayout(k, "", "NuPhy WH80", n, hasNuPhy); !ok {
		t.Fatal("WH80 interface rejected")
	}
	n.Usage = 6
	if _, ok := matchPowerLayout(k, "", "NuPhy WH80", n, hasNuPhy); ok {
		t.Fatal("standard keyboard interface accepted")
	}
	c := hidCaps{UsagePage: 0xff01, Usage: 1, FeatureLength: 65}
	ids := func(k uintptr, id byte) bool { return k == 2 && (id == 0x11 || id == 0x12) }
	if ok, long := extraLayout(mchoseClassic, c, ids); !ok || !long {
		t.Fatal("未找到 A7 Pro")
	}
	if ok, long := extraLayout(mchoseClassic, c, func(_ uintptr, id byte) bool { return id == 0x11 }); !ok || long {
		t.Fatal("无长报告时应只读电量")
	}
	c.UsagePage = 0xff0b
	if ok, _ := extraLayout(mchoseClassic, c, ids); ok {
		t.Fatal("匹配了错误的厂商通道")
	}
	c = hidCaps{UsagePage: 0xffc1, Usage: 1, InputLength: 64, OutputLength: 64}
	has := func(k uintptr, id byte) bool { return k == 0 && id == 0xb4 || k == 1 && id == 0xb3 }
	if ok, _ := extraLayout(vgnKC2, c, has); !ok {
		t.Fatal("KC2 输入输出 ID 不同")
	}
	c.OutputLength = 63
	if ok, _ := extraLayout(vgnKC2, c, has); ok {
		t.Fatal("报告长度不匹配")
	}
}
