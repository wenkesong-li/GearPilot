//go:build windows

package main

import "testing"

func TestExtraDispatch(t *testing.T) {
	if realtekMouse("G3 Mouse") != "" || realtekMouse("G3 Mouse 8K") != "MCHOSE G3 Ultra 8K" || realtekMouse("A5 ultra") != "MCHOSE A5 Ultra" {
		t.Fatal("共享 Realtek PID 产品名处理错误")
	}
	for path, want := range map[string]bool{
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
