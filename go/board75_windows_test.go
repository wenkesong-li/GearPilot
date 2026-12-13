//go:build windows

package main

import "testing"

func TestBoard75CollectionFilter(t *testing.T) {
	for _, tc := range []struct {
		key  usbID
		name string
		path string
		caps hidCaps
		id   byte
	}{
		{usbID{0x258a, 0x010c}, "F75", "hid#vid_258a&pid_010c&mi_01#test", hidCaps{UsagePage: 0xff00, FeatureLength: 520}, 6},
		{ak820Receiver, "2.4G Dongle", "hid#vid_0c45&pid_fdfd&mi_03#test", hidCaps{UsagePage: 0xff60, Usage: 0x61, InputLength: 33, OutputLength: 33}, 0},
		{usbID{0x3837, 0x2021}, "MCHOSE G75 V2", "hid#vid_3837&pid_2021&mi_01#test", hidCaps{UsagePage: 1, InputLength: 65, OutputLength: 65}, 0},
	} {
		has := func(kind uintptr, id byte) bool { return id == tc.id && (kind == 2) == (tc.id == 6) }
		if !boardLayout(tc.key, tc.path, tc.name, tc.caps, has) {
			t.Fatal(tc.name)
		}
		input := tc.caps
		input.UsagePage = 1
		input.Usage = 6
		if boardLayout(tc.key, tc.path, tc.name, input, has) || boardLayout(tc.key, tc.path, "Wireless Mouse", tc.caps, has) || boardLayout(tc.key, tc.path, tc.name, tc.caps, func(uintptr, byte) bool { return false }) {
			t.Fatalf("unexpected control collection %s", tc.name)
		}
		key, _ := extraPathID(tc.path)
		if key != tc.key {
			t.Fatal("wrong USB routing")
		}
	}
}

func TestBoard75DeviceIntegration(t *testing.T) {
	receiver := boardChannel{key: ak820Receiver}
	groups := map[string][]boardChannel{"a": {receiver}, "b": {{key: usbID{0x3837, 0x2021}}}}
	ds := attachBoards(nil, groups)
	if len(ds) != 1 || ds[0].Board != "g75" {
		t.Fatal("offline receiver should not be offered")
	}
	wired := guiReadDevice(ds[0])
	if wired.Board != "g75" || wired.Kind != "keyboard" || wired.Status != "online" || wired.Capabilities.Battery || wired.Battery.Percent != nil {
		t.Fatalf("bad USB view %+v", wired)
	}
	k := powerDevice("a", ak820Receiver, powerModels[ak820Receiver], "无线接收器", reading{Percent: 81}, "")
	ds = attachBoards([]device{k}, groups)
	if len(ds) != 2 || ds[0].Board != "ak820" || ds[0].configure == nil || *guiReadDevice(ds[0]).Battery.Percent != 81 {
		t.Fatal("did not merge power and management")
	}
	groups["a"] = append(groups["a"], receiver)
	ds = attachBoards([]device{k}, groups)
	if ds[0].Board != "" {
		t.Fatal("ambiguous control path")
	}
}
