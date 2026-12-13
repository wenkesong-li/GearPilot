package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// MX 8.3 TKL 2.4 GHz（非 Pro）。只开放已核对过描述符和表布局的接收器。
// 固件常量来源见 THIRD_PARTY_NOTICES.txt。界面不能指定报告、命令字或偏移。
const (
	mx83PID       = 0x01db
	mx83Firmware  = 0x0110
	mxKeys        = 126
	mxFn          = 104
	mxFnValue     = 0xa00100
	mxBlock       = 0x40
	mxMapStride   = 0x180
	mxColorStride = 0x180
	mxMacroStride = 0x400
)

var mxRates = []int{125, 250, 500, 1000, 2000, 4000}

type keyboardCommand struct {
	Op       string         `json:"op"`
	Revision string         `json:"revision,omitempty"`
	Profile  int            `json:"profile,omitempty"`
	Light    *keyboardLight `json:"light,omitempty"`
	Colors   []int          `json:"colors,omitempty"`
	Rate     int            `json:"rate,omitempty"`
	Bind     *keyboardBind  `json:"bind,omitempty"`
}
type keyboardBind struct {
	Slot   int          `json:"slot"`
	Target int          `json:"target"` // 物理目标键位；-1 表示恢复原键。
	Mods   int          `json:"mods"`
	Steps  []macroEvent `json:"steps,omitempty"`
}
type keyboardLight struct {
	On         bool    `json:"on"`
	Effect     byte    `json:"effect"`
	Brightness byte    `json:"brightness"`
	Speed      byte    `json:"speed"`
	Direction  byte    `json:"direction"`
	Random     bool    `json:"random"`
	RGB        [3]byte `json:"rgb"`
}
type keyboardProfile struct {
	Light keyboardLight `json:"light"`
	Rate  int           `json:"rate"`
}
type keyboardState struct {
	Revision    string             `json:"revision"`
	Active      int                `json:"active"`
	Profiles    [3]keyboardProfile `json:"profiles"`
	Keys        [mxKeys]int        `json:"keys"`
	Colors      [mxKeys]int        `json:"colors"`
	Macros      [][]macroEvent     `json:"macros"`
	MacroLocked bool               `json:"macroLocked"`
}

// 数值为 HID 键码，修饰键占第 2 字节。未列出的槽位不允许写入。
// 只支持核对过的 ANSI 布局，旋钮与其他保留位置原样保留。
var mxDefaults = func() (a [mxKeys]int) {
	for i, k := range map[int]int{
		0: 41, 1: 53, 2: 43, 3: 57, 4: 0x200, 5: 0x100, 7: 73, 8: 76, 14: 0x800, 16: 74, 17: 77,
		23: 0x400, 25: 75, 26: 78, 35: 80, 43: 82, 44: 81, 53: 79, 59: 44, 95: 0x4000,
		100: 45, 101: 47, 102: 52, 103: 56, 109: 46, 110: 48, 113: 101, 118: 42, 119: 49, 120: 40, 121: 0x2000, 122: 0x1000,
	} {
		a[i] = 0x200000 | k
	}
	for i := 0; i < 12; i++ {
		a[18+i*9] = 0x20003a + i
	}
	for i := 0; i < 10; i++ {
		a[10+i*9] = 0x20001e + i
	}
	for start, row := range map[int][]int{
		11: {20, 26, 8, 21, 23, 28, 24, 12, 18, 19},
		12: {4, 22, 7, 9, 10, 11, 13, 14, 15, 51},
		22: {29, 27, 6, 25, 5, 17, 16, 54, 55},
	} {
		for i, k := range row {
			a[start+i*9] = 0x200000 | k
		}
	}
	a[mxFn] = mxFnValue
	return
}()

func mxSlot(i int) bool { return i >= 0 && i < mxKeys && mxDefaults[i] != 0 }
func (c keyboardCommand) valid() bool {
	if c.Colors != nil {
		if c.Op != "light" || c.Light == nil || c.Light.Effect != 4 || len(c.Colors) != mxKeys {
			return false
		}
		for _, v := range c.Colors {
			if v < 0 || v > 0xffffff {
				return false
			}
		}
	}
	if c.Op == "read" {
		return c.Revision == "" && c.Profile == 0 && c.Light == nil && c.Rate == 0 && c.Bind == nil
	}
	if len(c.Revision) != 64 || c.Profile < 1 || c.Profile > 3 {
		return false
	}
	switch c.Op {
	case "switch", "restoreKeys":
		return c.Light == nil && c.Rate == 0 && c.Bind == nil
	case "rate":
		return c.Light == nil && slices.Contains(mxRates, c.Rate) && c.Bind == nil
	case "light":
		l := c.Light
		return l != nil && l.Effect <= 11 && l.Brightness <= 4 && l.Speed <= 4 && l.Direction <= 1 && c.Rate == 0 && c.Bind == nil
	case "bind":
		k := c.Bind
		if k == nil || c.Light != nil || c.Rate != 0 || !mxSlot(k.Slot) {
			return false
		}
		if k.Steps != nil {
			return k.Target == -1 && k.Mods == 0 && validMacro(k.Steps)
		}
		if k.Target == -1 {
			return k.Mods == 0
		}
		return mxSlot(k.Target) && k.Mods >= 0 && k.Mods <= 15 && (k.Mods == 0 || mxDefaults[k.Target]&255 != 0)
	}
	return false
}

func (s *guiService) keyboard(id string, c keyboardCommand) (keyboardState, error) {
	if strings.TrimSpace(id) == "" || !c.valid() {
		return keyboardState{}, errors.New("键盘操作参数无效")
	}
	if err := s.begin(); err != nil {
		return keyboardState{}, err
	}
	defer s.mu.Unlock()
	list, err := s.enumerate()
	defer closeDevices(list)
	if err != nil {
		return keyboardState{}, err
	}
	d, err := uniqueDevice(list, id)
	if err != nil {
		return keyboardState{}, err
	}
	k, ok := d.Backend.(*cherryKeyboard)
	if !ok || k == nil || d.Info.Kind != "键盘" || d.VID != cherryVID || d.PID != mx83PID || k.manage == nil {
		return keyboardState{}, errors.New("此键盘尚未支持板载管理")
	}
	return k.manage(c)
}

type mxTransport func([64]byte) ([]byte, error)

func mxRequest(cmd byte, offset, n int, data []byte) [64]byte {
	q := [64]byte{4, 0, 0, cmd, byte(n), byte(offset), byte(offset >> 8)}
	if len(data) > 0 {
		q[7] = 0x55
		copy(q[8:], data)
	}
	var sum uint16
	for _, v := range q[3:] {
		sum += uint16(v)
	}
	binary.LittleEndian.PutUint16(q[1:], sum)
	return q
}
func (x mxTransport) send(q [64]byte) ([]byte, error) {
	r, err := x(q)
	if err != nil {
		return nil, err
	}
	if !mxMatches(q, r) || (r[7] != 0 && r[7] != q[7]) {
		return nil, errors.New("键盘未确认请求，请唤醒设备并重新读取")
	}
	return r[8 : 8+int(q[4])], nil
}
func mxMatches(q [64]byte, r []byte) bool {
	if len(r) != 64 {
		return false
	}
	if bytes.Equal(q[:7], r[:7]) {
		return true
	}
	// 部分接收器把自定义颜色的确认标记为 0xAA，只接受完整回显。
	return q[3] == 0x0b && r[0] == 4 && r[3] == 0xaa && bytes.Equal(q[4:], r[4:])
}
func (x mxTransport) read(cmd byte, offset, size int) ([]byte, error) {
	out := make([]byte, 0, size)
	for len(out) < size {
		chunk, err := x.send(mxRequest(cmd, offset+len(out), min(size-len(out), 24), nil))
		if err != nil {
			return nil, err
		}
		out = append(out, chunk...)
	}
	return out, nil
}
func (l keyboardLight) header() []byte {
	b := []byte{l.Effect, l.Brightness, 4 - l.Speed, l.Direction, 0, l.RGB[0], l.RGB[1], l.RGB[2]}
	if l.Random {
		b[4] = 1
	}
	return b
}
func mxKey(data []byte, i int) int {
	return int(data[3*i])<<16 | int(data[3*i+1])<<8 | int(data[3*i+2])
}

func (x mxTransport) load() (s keyboardState, err error) {
	cap, err := x.read(3, 0, 7)
	if err != nil {
		return s, err
	}
	if !bytes.Equal(cap, []byte{0xaa, 0x55, 0, 0, 3, 128, 8}) {
		return s, errors.New("键盘配置容量与 MX 8.3 不匹配")
	}
	p, err := x.read(5, 0, 1)
	if err != nil {
		return s, err
	}
	if p[0] > 2 {
		return s, errors.New("板载配置编号无效")
	}
	s.Active = int(p[0]) + 1
	for i := range s.Profiles {
		base := i * mxBlock
		l, e := x.read(5, base+1, 8)
		if e != nil {
			return s, e
		}
		off, e := x.read(5, base+0x15, 1)
		if e != nil {
			return s, e
		}
		rate, e := x.read(5, base+0x36, 1)
		if e != nil {
			return s, e
		}
		if l[0] > 11 || l[1] > 4 || l[2] > 4 || l[3] > 1 || l[4] > 1 || off[0] > 1 || int(rate[0]) >= len(mxRates) {
			return s, fmt.Errorf("配置 %d 含有未识别的灯光或回报率，已停止操作", i+1)
		}
		s.Profiles[i] = keyboardProfile{keyboardLight{off[0] == 0, l[0], l[1], 4 - l[2], l[3], l[4] == 1, [3]byte(l[5:])}, mxRates[rate[0]]}
	}
	defaults, e := x.read(7, 0, mxKeys*3)
	if e != nil {
		return s, e
	}
	for i, k := range mxDefaults {
		if k != 0 && mxKey(defaults, i) != k {
			return s, errors.New("原厂键位与 MX 8.3 美式布局不匹配，已停止操作")
		}
	}
	keys, e := x.read(8, int(p[0])*mxMapStride, mxKeys*3)
	if e != nil {
		return s, e
	}
	for i := range s.Keys {
		s.Keys[i] = mxKey(keys, i)
	}
	colors, e := x.read(0x0a, int(p[0])*mxColorStride, mxKeys*3)
	if e != nil {
		return s, e
	}
	for i := range s.Colors {
		s.Colors[i] = mxKey(colors, i)
	}
	if err = x.loadMacros(&s); err != nil {
		return s, err
	}
	last, e := x.read(5, 0, 1)
	if e != nil {
		return s, e
	}
	if !bytes.Equal(p, last) {
		return s, errors.New("读取期间切换了板载配置，请重新读取")
	}
	raw, _ := json.Marshal(s)
	s.Revision = fmt.Sprintf("%x", sha256.Sum256(raw))
	return s, nil
}

type mxEdit struct {
	cmd    byte
	offset int
	data   []byte
}

func (s *keyboardState) plan(c keyboardCommand) (edits []mxEdit, err error) {
	if !c.valid() || c.Revision != s.Revision || c.Op != "switch" && c.Profile != s.Active {
		return nil, errors.New("板载配置已变化，请重新读取后再设置")
	}
	idx := s.Active - 1
	base := idx * mxBlock
	current := s.Profiles[idx]
	switch c.Op {
	case "restoreKeys":
		// 先恢复物理 Fn，再移除用户配置的辅助 Fn。跳过旋钮等保留位置。
		for i, v := range mxDefaults {
			if v == 0 || v == s.Keys[i] {
				continue
			}
			e := mxEdit{9, idx*mxMapStride + i*3, []byte{byte(v >> 16), byte(v >> 8), byte(v)}}
			if i == mxFn {
				edits = append([]mxEdit{e}, edits...)
			} else {
				edits = append(edits, e)
			}
		}
	case "switch":
		if c.Profile != s.Active {
			edits = append(edits, mxEdit{6, 0, []byte{byte(c.Profile - 1)}})
		}
	case "rate":
		if current.Rate != c.Rate {
			edits = append(edits, mxEdit{6, base + 0x36, []byte{byte(slices.Index(mxRates, c.Rate))}})
		}
	case "light":
		l := *c.Light
		for i, v := range c.Colors {
			if s.Colors[i] == v {
				continue
			}
			if !mxSlot(i) {
				return nil, errors.New("不允许修改保留位置的颜色")
			}
			edits = append(edits, mxEdit{0x0b, idx*mxColorStride + i*3, []byte{byte(v >> 16), byte(v >> 8), byte(v)}})
		}
		if l.On != current.Light.On {
			flag := byte(1)
			if l.On {
				flag = 0
			}
			edits = append(edits, mxEdit{6, base + 0x15, []byte{flag}})
		}
		if !bytes.Equal(current.Light.header(), l.header()) || l.On && !current.Light.On {
			edits = append(edits, mxEdit{6, base + 1, l.header()})
		}
	case "bind":
		k := c.Bind
		v := mxDefaults[k.Slot]
		if k.Target != -1 {
			v = mxDefaults[k.Target] | (k.Mods << 8)
		}
		if k.Steps != nil {
			var data []byte
			v, data, err = s.planMacro(k)
			if err != nil {
				return nil, err
			}
			edits = append(edits, mxEdit{0x15, idx * mxMacroStride, data})
		}
		if v != s.Keys[k.Slot] {
			if s.Keys[k.Slot] == mxFnValue {
				found := false
				for i, o := range s.Keys {
					if mxSlot(i) && i != k.Slot && o == mxFnValue {
						found = true
					}
				}
				if !found {
					return nil, errors.New("请先把另一个按键设为 Fn，保留至少一个 Fn 键")
				}
			}
			edits = append(edits, mxEdit{9, idx*mxMapStride + k.Slot*3, []byte{byte(v >> 16), byte(v >> 8), byte(v)}})
		}
	}
	return edits, nil
}

// 即使写入失败也结束本次会话。不重试写入，逐段读回并再次检查当前配置。
func (x mxTransport) apply(edits []mxEdit) (err error) {
	defer func() { _, end := x.send(mxRequest(2, 0, 0, nil)); err = errors.Join(err, end) }()
	if _, err = x.send(mxRequest(1, 0, 0, nil)); err != nil {
		return err
	}
	for _, e := range edits {
		for pos := 0; pos < len(e.data); pos += 24 {
			part := e.data[pos:min(pos+24, len(e.data))]
			if _, err = x.send(mxRequest(e.cmd, e.offset+pos, len(part), part)); err != nil {
				return err
			}
		}
	}
	return nil
}

// 除了逐块比对，还要核对最后一次读取时实际启用的配置和目标项。
func (s *keyboardState) confirms(c keyboardCommand) bool {
	if s.Active != c.Profile {
		return false
	}
	p := s.Profiles[s.Active-1]
	switch c.Op {
	case "switch":
		return true
	case "rate":
		return p.Rate == c.Rate
	case "light":
		return p.Light == *c.Light && (c.Colors == nil || slices.Equal(s.Colors[:], c.Colors))
	case "restoreKeys":
		for i, v := range mxDefaults {
			if v != 0 && s.Keys[i] != v {
				return false
			}
		}
		return true
	case "bind":
		k := c.Bind
		v := s.Keys[k.Slot]
		if k.Steps != nil {
			n := mxMacroIndex(v)
			return !s.MacroLocked && n >= 0 && n < len(s.Macros) && slices.Equal(s.Macros[n], k.Steps)
		}
		if k.Target < 0 {
			return v == mxDefaults[k.Slot]
		}
		return v == (mxDefaults[k.Target] | (k.Mods << 8))
	}
	return false
}

func (x mxTransport) manage(c keyboardCommand) (keyboardState, error) {
	if !c.valid() {
		return keyboardState{}, errors.New("键盘设置参数无效")
	}
	before, err := x.load()
	if err != nil || c.Op == "read" {
		return before, err
	}
	edits, err := before.plan(c)
	if err != nil || len(edits) == 0 {
		return before, err
	}
	if err = x.apply(edits); err != nil {
		return keyboardState{}, fmt.Errorf("写入未确认，可能已部分生效，请重新读取。%w", err)
	}
	for _, e := range edits {
		data, err := x.read(e.cmd-1, e.offset, len(e.data))
		if err != nil || !bytes.Equal(data, e.data) {
			return keyboardState{}, errors.New("键盘读回与请求不一致，可能已部分生效，请重新读取")
		}
	}
	after, err := x.load()
	if err != nil || !after.confirms(c) {
		return keyboardState{}, errors.New("写入后无法确认当前配置，请重新读取")
	}
	return after, nil
}
