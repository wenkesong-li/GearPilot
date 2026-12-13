package main

// PAW3395SE 的寄存器编码不是连续整数。第一个缺号是 7，其余每 20 个
// 编码跳过余数为 6、13、0 的位置。实测样本 800 / 1600 / 3200 → 12 / 25 / 4B。
// 参考 OpenMouse 的 PAW3395SE 测试和 R1SE+ 的 ATK HUB 编码表。
var r1DPIUnits = func() [256]int {
	var units [256]int
	dpi := 0
	for code := 1; code <= 235; code++ {
		if code == 7 || code > 7 && (code%20 == 6 || code%20 == 13 || code%20 == 0) {
			continue
		}
		dpi += 50
		units[code] = dpi
	}
	return units
}()

func encodeR1DPI(d dpiValue) ([4]byte, bool) {
	var b [4]byte
	for i, v := range []int{d.X, d.Y} {
		if v < 200 || v > 18000 || v%50 != 0 {
			return b, false
		}
		if v > 10000 {
			if v%100 != 0 {
				return b, false
			}
			v /= 2
			b[2] |= 2 << (4 * i)
		}
		for code, dpi := range r1DPIUnits {
			if dpi == v {
				b[i] = byte(code)
				break
			}
		}
		if b[i] == 0 {
			return b, false
		}
	}
	b[3] = 0x55 - sumBytes(b[:3])
	return b, true
}

func decodeR1DPI(b []byte) (dpiValue, bool) {
	if len(b) != 4 || sumBytes(b) != 0x55 || b[2]&^0x22 != 0 {
		return dpiValue{}, false
	}
	var axes [2]int
	for i := range axes {
		v := r1DPIUnits[b[i]]
		if b[2]&(2<<(4*i)) != 0 {
			if v <= 5000 {
				return dpiValue{}, false
			}
			v *= 2
		}
		if v < 200 || v > 18000 {
			return dpiValue{}, false
		}
		axes[i] = v
	}
	return dpiValue{axes[0], axes[1]}, true
}
