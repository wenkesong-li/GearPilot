package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"time"
)

func akFrame(cmd, index byte, data []byte) []byte {
	q := make([]byte, 33)
	q[1], q[2], q[3] = cmd, byte(len(data)), index
	copy(q[4:], data)
	q[32] = sumPower(q[:32])
	return q
}

func akMacro(steps []macroEvent) []byte {
	// 100 LE offsets. An unused entry is all FF. The firmware expects an extra
	// 64-byte block for the trailer after the rounded-up image.
	end := 400 + 8 + len(steps)*8
	b := make([]byte, ((end+63)/64+1)*64)
	for i := range b[:400] {
		b[i] = 0xff
	}
	binary.LittleEndian.PutUint32(b, 400)
	binary.LittleEndian.PutUint16(b[400:], uint16(len(steps)*2))
	for i, s := range steps {
		off := 408 + i*8
		b[off+2] = byte(s.Key)
		b[off+3] = 0x30
		if s.Down {
			b[off+3] = 0xb0
		}
		binary.LittleEndian.PutUint16(b[off+4:], uint16(max(10, s.Delay)))
		b[off+7] = 0x50
	}
	copy(b[len(b)-2:], []byte{0xaa, 0x55})
	return b
}

func ak820Plan(c boardCommand, p boardPort) (boardPlan, error) {
	var plan boardPlan
	_, e := p.transfer(akFrame(2, 0, nil), func(b []byte) bool { return len(b) == 33 && bytes.Equal(b[:4], []byte{0, 2, 0, 0}) })
	if e != nil {
		return plan, e
	}
	heartbeat := akFrame(0x20, 0, []byte{0})
	_, e = p.transfer(heartbeat, func(b []byte) bool {
		return len(b) == 33 && bytes.Equal(b[:4], heartbeat[:4]) && b[4] > 0 && b[4] <= 100
	})
	if e != nil {
		return plan, e
	}
	var cmd, slot byte
	var data []byte
	if c.Op == "light" {
		cmd = 5
		data = make([]byte, 16)
		data[14], data[15] = 0xaa, 0x55
		if c.Brightness > 0 {
			data[0] = []byte{1, 7}[c.Effect]
			copy(data[1:], boardPalette[c.Color][:])
			data[9] = byte(max(1, (c.Brightness*5+50)/100))
			data[10] = byte(1 + c.Speed)
		}
		plan.message = fmt.Sprintf("更新主灯效，亮度 %d / 5。亮度为零时关灯。", data[9])
	} else {
		i, e := mappedSlot(ak820Slots, c)
		if e != nil {
			return plan, e
		}
		slot = byte(i)
		cmd = 3
		if c.Fn {
			cmd = 0x0d
		}
		data = []byte{2, 0, byte(c.Target), 0}
		plan.message = "仅更新所选键位。接收器无法读回当前映射，写入后请按键验证。"
		if c.Op == "macro" {
			data = []byte{6, 0, 1, 1}
			plan.message = "将整个板载宏库替换为此宏，并绑定所选键。旧宏绑定可能改变，请先用原驱动备份。"
		}
	}
	plan.run = func() (bool, error) {
		if c.Op == "macro" {
			img := akMacro(c.Steps)
			for at := 0; at < len(img); at += 28 {
				q := akFrame(9, byte(at/28), img[at:min(at+28, len(img))])
				if _, e := p.transfer(q, func(b []byte) bool { return len(b) == 33 && bytes.Equal(b[:4], q[:4]) }); e != nil {
					return false, e
				}
				time.Sleep(3 * time.Millisecond)
			}
		}
		return false, p.send(akFrame(cmd, slot, data))
	}
	return plan, nil
}
