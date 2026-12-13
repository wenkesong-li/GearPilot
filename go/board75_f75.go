package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"time"
)

func f75Block(p boardPort, cmd, layer byte, n int, data []byte) ([]byte, error) {
	out := make([]byte, n)
	for at := 0; at < n; at += 512 {
		k := min(n-at, 512)
		q := make([]byte, 520)
		q[0], q[1], q[2], q[4], q[5] = 6, cmd, layer, byte((n+511)/512), byte(at/512)
		binary.LittleEndian.PutUint16(q[6:], uint16(k))
		if data != nil {
			copy(q[8:], data[at:at+k])
		}
		b, e := p.feature(q, data == nil)
		if e != nil {
			return nil, e
		}
		if data == nil {
			if len(b) != 520 || b[0] != 6 {
				return nil, errFrame
			}
			copy(out[at:], b[8:8+k])
		}
	}
	return out, nil
}

func f75Macro(steps []macroEvent) []byte {
	// One address/length pair, then UTF-16LE display name and four-byte action records.
	b := []byte{4, 0, 0, 0, 4, 'G', 0, 'P', 0}
	for _, s := range steps {
		flags := byte(0)
		if s.Key >= 224 {
			flags = 0x10
		}
		if !s.Down {
			flags |= 0x80
		}
		b = append(b, flags|byte(s.Delay>>16), byte(s.Delay>>8), byte(s.Delay), byte(s.Key))
	}
	binary.LittleEndian.PutUint16(b[2:], uint16(len(b)-4))
	return b
}

func f75Plan(c boardCommand, p boardPort) (boardPlan, error) {
	var plan boardPlan
	led, e := f75Block(p, 0x84, 0, 128, nil)
	if e != nil {
		return plan, e
	}
	if !bytes.Equal(led[126:], []byte{0x5a, 0xa5}) {
		return plan, errBoardLayout
	}
	base, e := f75Block(p, 0x83, 0, 512, nil)
	if e != nil {
		return plan, e
	}
	// 258A:010C is shared. Check the physical Fn marker and several independent anchors.
	anchors := 0
	for _, u := range []int{4, 7, 12, 16, 20, 30, 37, 43, 44, 58, 65, 79} {
		i := f75Slots[u] * 4
		if bytes.Equal(base[i:i+4], []byte{0, 0, 0, byte(u)}) {
			anchors++
		}
	}
	if anchors < 5 || !bytes.Equal(base[53*4:54*4], []byte{13, 0, 0, 0}) {
		return plan, errBoardLayout
	}
	var old, next []byte
	var cmd, layer byte
	if c.Op == "light" {
		old = led
		next = bytes.Clone(old)
		next[9], next[10] = 0, byte(1+c.Effect)
		offset := 0x3a + 2*c.Effect
		next[offset] = byte(max(1, (c.Brightness*9+50)/100))
		next[offset+1] = byte(c.Speed<<4 | c.Color)
		plan.message = fmt.Sprintf("更新主灯效，亮度 %d / 9。", next[offset])
		if c.Brightness == 0 {
			next = bytes.Clone(old)
			next[9], next[10] = 0, 0
			plan.message = "关闭键盘背光。"
		}
		cmd = 4
	} else {
		i, e := mappedSlot(f75Slots, c)
		if e != nil {
			return plan, e
		}
		cmd = 3
		old = base
		if c.Fn {
			layer = 1
			old, e = f75Block(p, 0x83, 1, 512, nil)
			if e != nil {
				return plan, e
			}
			if bytes.Equal(old, base) || bytes.Equal(old, make([]byte, 512)) || bytes.Equal(old, bytes.Repeat([]byte{255}, 512)) {
				return plan, errBoardLayout
			}
		}
		next = bytes.Clone(old)
		code := []byte{0, 0, 0, byte(c.Target)}
		plan.message = "更新所选层的一个键，保留其他键位。"
		if c.Op == "macro" {
			code = []byte{3, 1, 1, 0}
			plan.message = "替换整个板载宏库为此宏，并绑定到所选键。其他使用宏槽 0 的键也会执行新宏。"
		}
		copy(next[i*4:], code)
	}
	plan.before = append(bytes.Clone(base), old...)
	plan.run = func() (bool, error) {
		if _, e := f75Block(p, cmd, layer, len(next), next); e != nil {
			return false, e
		}
		if c.Op == "macro" {
			time.Sleep(100 * time.Millisecond)
			buf := f75Macro(c.Steps)
			if _, e := f75Block(p, 5, 0, len(buf), buf); e != nil {
				return false, e
			}
		}
		if cmd == 4 {
			time.Sleep(400 * time.Millisecond)
		}
		got, e := f75Block(p, cmd|0x80, layer, len(next), nil)
		if e != nil {
			return false, e
		}
		return c.Op != "macro", sameBoardBytes(next, got)
	}
	return plan, nil
}
