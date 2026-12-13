package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
)

type glwBoard struct{ p boardPort }

func (g glwBoard) packet(cmd byte, offset, n int, data []byte) ([]byte, error) {
	q := make([]byte, 65)
	q[1], q[2], q[5] = 0x55, cmd, byte(n)
	binary.LittleEndian.PutUint16(q[6:], uint16(offset))
	copy(q[9:], data)
	q[4] = sumPower(q[5 : 9+n])
	b, e := g.p.transfer(q, func(b []byte) bool {
		if len(b) != 65 || b[0] != 0 || b[2] != cmd || b[3] != 0 {
			return false
		}
		if b[1] == 0xab {
			return true
		}
		m := int(b[5])
		return b[1] == 0xaa && m <= 56 && bytes.Equal(b[6:9], q[6:9]) && b[4] == sumPower(b[5:9+m])
	})
	if e != nil {
		return nil, e
	}
	if b[1] != 0xaa {
		return nil, errors.New("键盘拒绝此配置命令")
	}
	if data == nil && int(b[5]) != n {
		return nil, errFrame
	}
	return bytes.Clone(b[9 : 9+int(b[5])]), nil
}

func (g glwBoard) read(cmd byte, off, n int) ([]byte, error) {
	b := make([]byte, 0, n)
	for len(b) < n {
		part, e := g.packet(cmd, off+len(b), min(n-len(b), 56), nil)
		if e != nil {
			return nil, e
		}
		b = append(b, part...)
	}
	return b, nil
}

func (g glwBoard) writeVerified(read, write byte, off int, data []byte) error {
	for i := 0; i < len(data); i += 56 {
		v := data[i:min(i+56, len(data))]
		if _, e := g.packet(write, off+i, len(v), v); e != nil {
			return e
		}
		got, e := g.read(read, off+i, len(v))
		if e != nil {
			return e
		}
		if e = sameBoardBytes(v, got); e != nil {
			return e
		}
	}
	return nil
}

// M HUB uses two overlapping reports for one 64-byte profile. Keep all
// non-lighting settings and compare the complete stored block afterwards.
func (g glwBoard) setLighting(profile int, original, light []byte) error {
	base := 64 * profile
	cfg, err := g.read(5, base, 64)
	if err != nil {
		return err
	}
	if !bytes.Equal(original, cfg) || cfg[0]&1 != 0 || cfg[1]&1 != 0 {
		return errors.New("配置已更改或键盘正在切层，请松开 Fn 后重新预览")
	}
	copy(cfg[8:17], light)
	for _, off := range []int{0, 8} {
		if _, err = g.packet(6, base+off, 56, cfg[off:off+56]); err != nil {
			return err
		}
	}
	got, err := g.read(5, base, 64)
	if err != nil {
		return err
	}
	return sameBoardBytes(cfg, got)
}

func g75Profile(b []byte) (int, error) {
	if len(b) < 6 || b[1] < 1 || b[1] > 4 || b[0] >= b[1] {
		return 0, errBoardLayout
	}
	used := 0
	for _, v := range b[2:6] {
		if v >= 4 || used&(1<<v) != 0 {
			return 0, errBoardLayout
		}
		used |= 1 << v
	}
	return int(b[2+b[0]]), nil
}

// Only write to the unused tail of a known macro bank. Install the new pointer
// after the records and cloud metadata have both been verified.
func g75Macro(bank []byte, steps []macroEvent) ([]byte, int, error) {
	if len(bank) != 2048 {
		return nil, 0, errBoardLayout
	}
	b := bytes.Clone(bank)
	if bytes.Equal(b, make([]byte, len(b))) {
		for i := 0; i < 16; i++ {
			binary.LittleEndian.PutUint16(b[i*2:], 64)
		}
		copy(b[32:], []byte{0x81, 0x7e})
		copy(b[50:], []byte{'M', 'C', 68, 0})
		b[66] = 0x80
	}
	cloud := int(binary.LittleEndian.Uint16(b[52:]))
	if !bytes.Equal(b[32:34], []byte{0x81, 0x7e}) || !bytes.Equal(b[50:52], []byte("MC")) || cloud < 68 || cloud%4 != 0 || cloud+96 > len(b) || !bytes.Equal(b[64:68], []byte{0, 0, 0x80, 0}) {
		return nil, 0, errBoardLayout
	}
	slot := -1
	for i := 0; i < 16; i++ {
		offset := int(binary.LittleEndian.Uint16(b[i*2:]))
		if offset == 64 && slot < 0 && bytes.Equal(b[cloud+i*6:cloud+i*6+6], make([]byte, 6)) {
			slot = i
		}
		if offset < 64 || offset+4 > cloud || offset%4 != 0 {
			return nil, 0, errBoardLayout
		}
	}
	records := make([]byte, len(steps)*4)
	for i, s := range steps {
		a := records[i*4:]
		binary.LittleEndian.PutUint16(a, uint16(max(4, s.Delay)))
		a[2], a[3] = 2, byte(s.Key)
		if s.Key >= 224 {
			a[2], a[3] = 1, 1<<uint(s.Key-224)
		}
		if s.Down {
			a[2] |= 0x40
		}
		if i == len(steps)-1 {
			a[2] |= 0x80
		}
	}
	for i := 0; i < 16; i++ {
		offset := int(binary.LittleEndian.Uint16(b[i*2:]))
		if offset >= 68 && offset+len(records) <= cloud && bytes.Equal(b[offset:offset+len(records)], records) {
			return b, i, nil
		}
	}
	if slot < 0 {
		return nil, 0, errors.New("没有可用的板载宏槽")
	}
	start := cloud + 96
	end := start + len(records)
	if end+96 > len(b) || !bytes.Equal(b[start:end+96], make([]byte, end+96-start)) {
		return nil, 0, errors.New("没有足够的已确认空闲空间，请在 M HUB 中整理宏库")
	}
	copy(b[end:end+96], b[cloud:cloud+96])
	copy(b[start:end], records)
	binary.LittleEndian.PutUint16(b[slot*2:], uint16(start))
	binary.LittleEndian.PutUint16(b[52:], uint16(end))
	return b, slot, nil
}

func g75Plan(c boardCommand, p boardPort) (boardPlan, error) {
	var plan boardPlan
	g := glwBoard{p}
	info, e := g.read(4, 0, 56)
	if e != nil {
		return plan, e
	}
	profile, e := g75Profile(info)
	if e != nil {
		return plan, e
	}
	cfg, e := g.read(5, 64*profile, 64)
	if e != nil {
		return plan, e
	}
	if info[6] != 0xaa || info[7] != 0xbb || cfg[2] != 0xaa || cfg[3] != 0xbb || int(cfg[1])/4 != profile {
		return plan, errBoardLayout
	}
	plan.before = append(bytes.Clone(info), cfg[:4]...)
	current := func() error {
		now, e := g.read(4, 0, 56)
		if e != nil {
			return e
		}
		if e = sameBoardBytes(info, now); e != nil {
			return e
		}
		active, e := g.read(5, 64*profile, 4)
		if e != nil {
			return e
		}
		return sameBoardBytes(cfg[:4], active)
	}
	if c.Op == "light" {
		plan.before = append(plan.before, cfg[8:17]...)
		next := bytes.Clone(cfg[8:17])
		next[0] = []byte{3, 4}[c.Effect]
		next[1], next[2] = byte(c.Brightness), byte(4-c.Speed)
		next[4] = 0
		copy(next[6:], boardPalette[c.Color][:])
		if c.Brightness == 0 {
			next[0] = 255
		}
		plan.message = fmt.Sprintf("调整配置 %d 的主灯，亮度 %d%%。", profile+1, c.Brightness)
		plan.run = func() (bool, error) {
			if e := current(); e != nil {
				return false, e
			}
			return true, g.setLighting(profile, cfg, next)
		}
		return plan, nil
	}
	factory, e := g.read(7, 0, 384)
	if e != nil {
		return plan, e
	}
	index := -1
	for i := 0; i < 128; i++ {
		if bytes.Equal(factory[i*3:i*3+3], []byte{0x10, 0, byte(c.Key)}) {
			if index != -1 {
				return plan, errBoardLayout
			}
			index = i
		}
	}
	if index < 0 {
		return plan, errors.New("出厂布局中没有这个物理键")
	}
	plan.before = append(plan.before, byte(index))
	layer := int(cfg[1]) &^ 1
	if c.Fn {
		layer++
	}
	off := 512*layer + 3*index
	old, e := g.read(8, off, 3)
	if e != nil {
		return plan, e
	}
	if old[0] == 0xf0 && old[1] == 0xff {
		return plan, errors.New("所选键承担 Fn 切层功能，请选择其他键")
	}
	plan.before = append(plan.before, old...)
	desired := []byte{0x10, 0, byte(c.Target)}
	var bank, next []byte
	plan.message = fmt.Sprintf("更新配置 %d 的单个键位，写入后核对。", profile+1)
	if c.Op == "macro" {
		bank, e = g.read(0x0c, 0, 2048)
		if e != nil {
			return plan, e
		}
		var slot int
		next, slot, e = g75Macro(bank, c.Steps)
		if e != nil {
			return plan, e
		}
		desired = []byte{0x70, byte(slot), 1}
		plan.before = append(plan.before, bank...)
		plan.message = fmt.Sprintf("使用宏槽 %d 并绑定所选键，保留已有宏。", slot+1)
	}
	plan.run = func() (bool, error) {
		if e := current(); e != nil {
			return false, e
		}
		if next != nil {
			// Body first, header last. Any interrupted append leaves existing entries intact.
			for _, span := range [][2]int{{64, len(next)}, {32, 64}, {0, 32}} {
				for i := span[0]; i < span[1]; i += 56 {
					end := min(i+56, span[1])
					if bytes.Equal(bank[i:end], next[i:end]) {
						continue
					}
					if e := g.writeVerified(0x0c, 0x0d, i, next[i:end]); e != nil {
						return false, e
					}
				}
			}
		}
		if e := current(); e != nil {
			return false, e
		}
		return true, g.writeVerified(8, 9, off, desired)
	}
	return plan, nil
}
