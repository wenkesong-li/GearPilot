package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"slices"
)

// 只接收成对、有限长度的按键事件。宏由键盘执行，程序不在系统中注册键盘钩子。
type macroEvent struct {
	Delay int  `json:"delay"`
	Down  bool `json:"down"`
	Key   int  `json:"key"` // 键盘页 HID usage，修饰键为 224..231。
}

func validMacro(events []macroEvent) bool {
	if len(events) < 2 || len(events) > 96 {
		return false
	}
	var held [232]bool
	count := 0
	total := 0
	for _, e := range events {
		if e.Delay < 1 || e.Delay > 5000 || e.Key < 4 || e.Key > 231 || e.Key < 224 && !slices.Contains(mxDefaults[:], 0x200000|e.Key) || held[e.Key] == e.Down {
			return false
		}
		held[e.Key] = e.Down
		total += e.Delay
		if e.Down {
			count++
		} else {
			count--
		}
		if count > 6 || total > 30000 {
			return false
		}
	}
	return count == 0
}

func mxMacroIndex(v int) int {
	if v&0xff00ff != 0x700000 {
		return -1
	}
	return (v >> 8) & 255
}

// 每个配置独占 1024 字节。只在结构和长度都可验证时编辑，保留未识别的厂商宏。
func encodeMacros(macros [][]macroEvent) ([]byte, error) {
	size := 16 + 6*len(macros)
	for _, steps := range macros {
		if !validMacro(steps) {
			return nil, errors.New("请检查宏的按下、抬起与延时")
		}
		size += 4 * len(steps)
	}
	if size > mxMacroStride {
		return nil, errors.New("当前板载配置的宏空间不足，请减少按键或延时步骤")
	}
	data := make([]byte, size)
	put := binary.LittleEndian.PutUint16
	put(data, 0x55aa)
	put(data[2:], uint16(size))
	put(data[4:], uint16(len(macros)))
	pos := 16 + 2*len(macros)
	for i, steps := range macros {
		put(data[16+i*2:], uint16(pos))
		put(data[pos:], uint16(len(steps)))
		pos += 4
		for _, e := range steps {
			put(data[pos:], uint16(e.Delay))
			typ, key := byte(0x0a), byte(e.Key)
			if key >= 224 {
				typ, key = 9, 1<<(key-224)
			}
			if e.Down {
				typ |= 0x80
			}
			data[pos+2], data[pos+3] = typ, key
			pos += 4
		}
	}
	return data, nil
}
func decodeMacros(data []byte) ([][]macroEvent, bool) {
	if len(data) < 16 || len(data) > mxMacroStride {
		return nil, false
	}
	get := binary.LittleEndian.Uint16
	n := int(get(data[4:]))
	if n > mxKeys || n*2+16 > len(data) {
		return nil, false
	}
	m := make([][]macroEvent, n)
	for i := range m {
		pos := int(get(data[16+2*i:]))
		if pos+4 > len(data) {
			return nil, false
		}
		count := int(get(data[pos:]))
		pos += 4
		if count > 96 || pos+count*4 > len(data) {
			return nil, false
		}
		for j := 0; j < count; j++ {
			typ, k := data[pos+2], int(data[pos+3])
			if typ&127 == 9 {
				if k == 0 || k&(k-1) != 0 {
					return nil, false
				}
				usage := 224
				for k > 1 {
					k >>= 1
					usage++
				}
				k = usage
			}
			m[i] = append(m[i], macroEvent{int(get(data[pos:])), typ&128 != 0, k})
			pos += 4
		}
	}
	encoded, err := encodeMacros(m)
	return m, err == nil && bytes.Equal(data, encoded)
}

func (x mxTransport) loadMacros(s *keyboardState) error {
	offset := (s.Active - 1) * mxMacroStride
	h, err := x.read(0x14, offset, 16)
	if err != nil {
		return err
	}
	s.Macros = [][]macroEvent{}
	if !bytes.Equal(h, make([]byte, 16)) {
		size := int(binary.LittleEndian.Uint16(h[2:]))
		if h[0] != 0xaa || h[1] != 0x55 || size < 16 || size > mxMacroStride {
			s.MacroLocked = true
			return nil
		}
		rest, err := x.read(0x14, offset+16, size-16)
		if err != nil {
			return err
		}
		macros, ok := decodeMacros(append(h, rest...))
		if !ok {
			s.MacroLocked = true
			return nil
		}
		s.Macros = macros
	}
	for _, v := range s.Keys {
		if v>>16 == 0x70 && (mxMacroIndex(v) < 0 || mxMacroIndex(v) >= len(s.Macros)) {
			s.MacroLocked = true
		}
	}
	return nil
}

func (s *keyboardState) planMacro(k *keyboardBind) (int, []byte, error) {
	if s.MacroLocked {
		return 0, nil, errors.New("当前配置含有无法安全编辑的宏，请在 CHERRY Utility 中管理")
	}
	macros := slices.Clone(s.Macros)
	// 选中键与其他键共用一个宏时，另分配位置，避免影响其他键。
	used := make([]bool, len(macros))
	for i, v := range s.Keys {
		if n := mxMacroIndex(v); n >= 0 && n < len(used) && i != k.Slot {
			used[n] = true
		}
	}
	idx := slices.Index(used, false)
	if idx < 0 {
		idx = len(macros)
		macros = append(macros, k.Steps)
	} else {
		macros[idx] = k.Steps
	}
	data, err := encodeMacros(macros)
	return 0x700000 | idx<<8, data, err
}
