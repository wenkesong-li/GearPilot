package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// These fixtures model the vendor reports, without opening any HID handles.
type boardFixture struct {
	blocks    map[byte][]byte
	writes    [][]byte
	drop      bool
	ignore    bool
	failAfter int
}

func newBoardFixture() *boardFixture {
	m := &boardFixture{blocks: map[byte][]byte{3: make([]byte, 1024), 4: make([]byte, 128), 5: make([]byte, 256), 7: make([]byte, 384), 8: make([]byte, 8192), 12: make([]byte, 2048)}}
	copy(m.blocks[4], []byte{1, 2, 0, 2, 1, 3, 0xaa, 0xbb})
	copy(m.blocks[4][126:], []byte{0x5a, 0xa5})
	for u, slot := range f75Slots {
		m.blocks[3][slot*4+3] = byte(u)
	}
	m.blocks[3][53*4] = 13
	m.blocks[3][512] = 2
	copy(m.blocks[5][128:], []byte{0, 8, 0xaa, 0xbb, 4})
	copy(m.blocks[7][24:], []byte{16, 0, 4})
	return m
}

func (m *boardFixture) send(b []byte) error {
	if m.drop || (m.failAfter > 0 && len(m.writes) >= m.failAfter) {
		return errAsleep
	}
	m.writes = append(m.writes, bytes.Clone(b))
	return nil
}

func (m *boardFixture) feature(q []byte, read bool) ([]byte, error) {
	if len(q) != 520 || q[0] != 6 || q[4] != 1 || q[5] != 0 {
		return nil, errFrame
	}
	n := int(binary.LittleEndian.Uint16(q[6:]))
	block := m.blocks[q[1]&0x7f][int(q[2])*512:]
	if read {
		b := make([]byte, 520)
		b[0] = 6
		copy(b[8:], block[:n])
		return b, nil
	}
	if e := m.send(q); e != nil {
		return nil, e
	}
	if !m.ignore {
		copy(block, q[8:8+n])
	}
	return nil, nil
}

func (m *boardFixture) transfer(q []byte, match func([]byte) bool) ([]byte, error) {
	if m.drop {
		return nil, errAsleep
	}
	b := bytes.Clone(q)
	switch len(q) {
	case 33:
		if q[32] != sumPower(q[:32]) {
			return nil, errFrame
		}
		switch q[1] {
		case 2:
		case 0x20:
			b[4] = 60
		case 9:
			if e := m.send(q); e != nil {
				return nil, e
			}
		default:
			return nil, errFrame
		}
	case 65:
		if q[1] != 0x55 || q[4] != sumPower(q[5:]) {
			return nil, errFrame
		}
		off, n := int(binary.LittleEndian.Uint16(q[6:])), int(q[5])
		b[1] = 0xaa
		switch q[2] {
		case 4, 5, 7, 8, 12:
			copy(b[9:], m.blocks[q[2]][off:off+n])
		case 6, 9, 13:
			if e := m.send(q); e != nil {
				return nil, e
			}
			if !m.ignore {
				copy(m.blocks[q[2]-1][off:], q[9:9+n])
			}
		default:
			return nil, errFrame
		}
		b[4] = sumPower(b[5:])
	default:
		return nil, errFrame
	}
	if !match(b) {
		return nil, errFrame
	}
	return b, nil
}

func previewBoard(t *testing.T, m *boardFixture, c boardCommand) boardCommand {
	t.Helper()
	n := len(m.writes)
	reply, e := applyBoard("board", c, m)
	if e != nil || reply.Applied || reply.Verified || len(reply.Revision) != 64 || len(m.writes) != n {
		t.Fatalf("preview %+v: %v", reply, e)
	}
	c.Revision = reply.Revision
	return c
}

func TestBoard75Operations(t *testing.T) {
	for _, model := range []string{"f75", "ak820", "g75"} {
		for _, op := range []string{"bind", "fn", "light", "macro"} {
			t.Run(model+"/"+op, func(t *testing.T) {
				m := newBoardFixture()
				c := boardCommand{Model: model, Op: "bind", Key: 4, Target: 5, Fn: op == "fn"}
				switch op {
				case "light":
					c = boardCommand{Model: model, Op: op, Brightness: 80, Effect: 1, Speed: 3, Color: 4}
				case "macro":
					c = boardCommand{Model: model, Op: op, Key: 4, Steps: []macroEvent{{50, true, 6}, {68, false, 6}}, ReplaceBank: model != "g75"}
				}
				c = previewBoard(t, m, c)
				if _, e := applyBoard("wrong-device", c, m); e == nil || len(m.writes) != 0 {
					t.Fatal("accepted a revision for another keyboard")
				}
				got, e := applyBoard("board", c, m)
				verify := model == "g75" || model == "f75" && op != "macro"
				if e != nil || !got.Applied || got.Verified != verify || len(m.writes) == 0 {
					t.Fatalf("apply %+v %v", got, e)
				}
				last := m.writes[len(m.writes)-1]
				switch model {
				case "f75":
					switch op {
					case "bind", "fn":
						layer := 0
						if c.Fn {
							layer = 1
						}
						if last[2] != byte(layer) || !bytes.Equal(last[44:48], []byte{0, 0, 0, 5}) || m.blocks[3][layer*512+39] != 5 {
							t.Fatal("wrong F75 layer or slot")
						}
					case "macro":
						if len(m.writes) != 2 || last[1] != 5 || !bytes.Equal(last[17:25], []byte{0, 0, 50, 6, 128, 0, 68, 6}) || !bytes.Equal(m.blocks[3][36:40], []byte{3, 1, 1, 0}) {
							t.Fatal("macro image or trigger")
						}
					case "light":
						if m.blocks[4][10] != 2 || m.blocks[4][60] != 7 || m.blocks[4][61] != 0x34 {
							t.Fatal("wrong F75 lighting record")
						}
					}
				case "ak820":
					commands := map[string]byte{"fn": 13, "bind": 3, "light": 5, "macro": 3}
					if last[1] != commands[op] || last[32] != sumPower(last[:32]) {
						t.Fatal("invalid AK820 header")
					}
					if op == "light" {
						if last[4] != 7 || last[5] != 255 || last[6] != 0 || last[7] != 255 || last[13] != 4 || last[18] != 0xaa || last[19] != 0x55 {
							t.Fatal("wrong AK820 light")
						}
					} else if last[3] != 56 {
						t.Fatal("wrong AK820 physical key")
					}
					if op == "macro" {
						var image []byte
						for i, b := range m.writes[:len(m.writes)-1] {
							if b[1] != 9 || int(b[3]) != i {
								t.Fatal("wrong page order")
							}
							image = append(image, b[4:4+int(b[2])]...)
						}
						if len(image) != 512 || image[411] != 0xb0 || image[419] != 0x30 || image[510] != 0xaa || image[511] != 0x55 || last[4] != 6 {
							t.Fatal("AK820 macro encoding")
						}
					}
				case "g75":
					off := 8*512 + 24
					if c.Fn {
						off += 512
					}
					switch op {
					case "light":
						if m.blocks[5][136] != 4 || m.blocks[5][137] != 80 || m.blocks[5][132] != 4 || m.blocks[5][142] != 255 {
							t.Fatal("wrong G75 profile")
						}
					case "macro":
						ptr := int(binary.LittleEndian.Uint16(m.blocks[12]))
						if !bytes.Equal(m.blocks[12][ptr:ptr+8], []byte{50, 0, 0x42, 6, 68, 0, 0x82, 6}) || !bytes.Equal(m.blocks[8][off:off+3], []byte{0x70, 0, 1}) {
							t.Fatal("G75 macro encoding")
						}
					default:
						if !bytes.Equal(m.blocks[8][off:off+3], []byte{16, 0, 5}) {
							t.Fatal("wrong G75 layer")
						}
					}
				}
			})
		}
	}
}

func TestBoard75Guards(t *testing.T) {
	m := newBoardFixture()
	c := boardCommand{Model: "g75", Op: "bind", Key: 4, Target: 5}
	ready := previewBoard(t, m, c)
	m.blocks[4][0] = 0
	if _, e := applyBoard("board", ready, m); e == nil || len(m.writes) != 0 {
		t.Fatal("switched profile")
	}
	m.blocks[4][0] = 1
	m.ignore = true
	if _, e := applyBoard("board", ready, m); e == nil {
		t.Fatal("missing readback accepted")
	}
	m = newBoardFixture()
	m.blocks[3][53*4] = 0
	c.Model = "f75"
	if _, e := applyBoard("board", c, m); !errors.Is(e, errBoardLayout) {
		t.Fatal("unrelated F75 matrix")
	}
	c.Model = "ak820"
	c.Fn = true
	c.Key = 41
	if _, e := applyBoard("board", c, m); e == nil {
		t.Fatal("reserved Fn key accepted")
	}
	c.Key = 4
	ready = previewBoard(t, m, c)
	m.drop = true
	if _, e := applyBoard("board", ready, m); e == nil || len(m.writes) > 0 {
		t.Fatal("offline receiver")
	}
	if (boardCommand{Model: "f75", Op: "macro", Key: 4, Steps: []macroEvent{{6, true, 4}, {6, false, 4}}}).valid() {
		t.Fatal("missing bank replacement consent")
	}
	if (boardCommand{Model: "g75", Op: "light", Color: 7}).valid() {
		t.Fatal("invalid light")
	}
}

func TestBoard75InterruptedMacro(t *testing.T) {
	for _, model := range []string{"f75", "ak820", "g75"} {
		m := newBoardFixture()
		c := boardCommand{Model: model, Op: "macro", Key: 4, ReplaceBank: model != "g75", Steps: []macroEvent{{50, true, 6}, {50, false, 6}}}
		c = previewBoard(t, m, c)
		m.failAfter = 1
		reply, err := applyBoard("board", c, m)
		if err == nil || !strings.Contains(err.Error(), "部分设置") || reply.Applied || reply.Verified || len(m.writes) != 1 {
			t.Fatalf("%s partial write was accepted or retried: %+v %v", model, reply, err)
		}
	}
}

func TestBoard75MacroAppendAndReuse(t *testing.T) {
	steps := []macroEvent{{60, true, 4}, {40, false, 4}}
	first, slot, err := g75Macro(make([]byte, 2048), steps)
	if err != nil || slot != 0 {
		t.Fatal(slot, err)
	}
	other, slot, err := g75Macro(first, []macroEvent{{12, true, 7}, {24, false, 7}})
	if err != nil || slot != 1 || !bytes.Equal(other[164:172], first[164:172]) {
		t.Fatal("existing macro changed", err)
	}
	again, slot, err := g75Macro(other, steps)
	if err != nil || slot != 0 || !bytes.Equal(other, again) {
		t.Fatal("duplicate macro was appended", err)
	}
	other[52], other[53] = 0xff, 0xff
	if _, _, err = g75Macro(other, steps); err == nil {
		t.Fatal("bad metadata offset")
	}
}

func TestBoard75Bridge(t *testing.T) {
	token := strings.Repeat("a", 64)
	c := boardCommand{Model: "g75", Op: "bind", Key: 4, Target: 5}
	request := desktopRequest{ID: "r1", Action: "onboard", Token: token, DeviceID: "board", Board: &c}
	b, _ := json.Marshal(request)
	r, e := decodeDesktopRequest(string(b), token)
	if e != nil {
		t.Fatal(e)
	}
	m := newBoardFixture()
	d := device{ID: "board", Board: "g75", Info: modelInfo{Kind: "键盘"}, configure: func(c boardCommand) (boardReply, error) { return applyBoard("board", c, m) }}
	svc := newGUIService(func() ([]device, error) { return []device{d}, nil })
	reply := executeDesktopRequest(svc, r)
	if reply.Error != "" || !reply.skipMonitor || reply.Result.(boardReply).Applied {
		t.Fatal(reply)
	}
	r.Board.Model = "f75"
	if executeDesktopRequest(svc, r).Error == "" {
		t.Fatal("cross-model write")
	}
	r.Action = "scan"
	b, _ = json.Marshal(r)
	if _, e = decodeDesktopRequest(string(b), token); e == nil {
		t.Fatal("accepted board body on scan")
	}
}
