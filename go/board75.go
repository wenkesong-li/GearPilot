package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

type boardCommand struct {
	Model       string       `json:"model"`
	Op          string       `json:"op"`
	Fn          bool         `json:"fn,omitempty"`
	Key         int          `json:"key,omitempty"`
	Target      int          `json:"target,omitempty"`
	Brightness  int          `json:"brightness,omitempty"`
	Effect      int          `json:"effect,omitempty"`
	Color       int          `json:"color,omitempty"`
	Speed       int          `json:"speed,omitempty"`
	Steps       []macroEvent `json:"steps,omitempty"`
	ReplaceBank bool         `json:"replaceBank,omitempty"`
	Revision    string       `json:"revision,omitempty"`
}

type boardReply struct {
	Revision string `json:"revision"`
	Message  string `json:"message"`
	Applied  bool   `json:"applied"`
	Verified bool   `json:"verified"`
}

func (c boardCommand) valid() bool {
	if c.Model != "f75" && c.Model != "ak820" && c.Model != "g75" {
		return false
	}
	if c.Revision != "" {
		b, e := hex.DecodeString(c.Revision)
		if e != nil || len(b) != 32 {
			return false
		}
	}
	if c.Op == "light" {
		return c.Brightness >= 0 && c.Brightness <= 100 && c.Key == 0 && c.Target == 0 && !c.Fn && len(c.Steps) == 0 && !c.ReplaceBank &&
			c.Effect >= 0 && c.Effect < 2 && c.Color >= 0 && c.Color < len(boardPalette) && c.Speed >= 0 && c.Speed <= 4
	}
	if !boardKey(c.Key) || c.Brightness != 0 || c.Color != 0 || c.Effect != 0 || c.Speed != 0 {
		return false
	}
	if c.Op == "bind" {
		return boardKey(c.Target) && len(c.Steps) == 0 && !c.ReplaceBank
	}
	return c.Op == "macro" && validMacro(c.Steps) && c.Target == 0 && !c.Fn && (c.ReplaceBank == (c.Model != "g75"))
}

var boardPalette = [][3]byte{
	{255, 0, 0}, {0, 255, 0}, {0, 0, 255}, {255, 255, 0}, {255, 0, 255}, {0, 255, 255}, {255, 255, 255},
}

func boardKey(k int) bool {
	return k >= 4 && k <= 82 && k != 50 && (k < 70 || k > 72)
}

type boardPort interface {
	// Feature reports (F75), interrupt request/reply (G75 and AK820), or output only (AK820).
	feature([]byte, bool) ([]byte, error)
	transfer([]byte, func([]byte) bool) ([]byte, error)
	send([]byte) error
}

type boardPlan struct {
	before  []byte
	message string
	run     func() (bool, error)
}

func applyBoard(id string, c boardCommand, p boardPort) (boardReply, error) {
	if !c.valid() {
		return boardReply{}, errors.New("键盘操作参数无效")
	}
	var plan boardPlan
	var e error
	switch c.Model {
	case "f75":
		plan, e = f75Plan(c, p)
	case "ak820":
		plan, e = ak820Plan(c, p)
	case "g75":
		plan, e = g75Plan(c, p)
	}
	if e != nil {
		return boardReply{}, e
	}
	rev := c.Revision
	c.Revision = ""
	h := sha256.New()
	fmt.Fprint(h, id, "\x00")
	if e = json.NewEncoder(h).Encode(c); e != nil {
		return boardReply{}, e
	}
	h.Write(plan.before)
	fingerprint := hex.EncodeToString(h.Sum(nil))
	if rev == "" {
		return boardReply{Revision: fingerprint, Message: plan.message}, nil
	}
	if fingerprint != rev {
		return boardReply{}, errors.New("设备配置或编辑内容已变化，请重新预览")
	}
	verified, e := plan.run()
	if e != nil {
		return boardReply{}, fmt.Errorf("写入未完成或读回失败，部分设置可能已经生效。请检查键盘后再操作：%w", e)
	}
	msg := "已写入并读回核对。"
	if !verified {
		msg = "已发送。当前协议无法核对完整写入结果，请在键盘上试用。"
	}
	return boardReply{Revision: fingerprint, Message: msg, Applied: true, Verified: verified}, nil
}

func (s *guiService) onboard(id string, c boardCommand) (boardReply, error) {
	if !c.valid() || id == "" {
		return boardReply{}, errors.New("设备或设置无效")
	}
	if e := s.begin(); e != nil {
		return boardReply{}, e
	}
	defer s.mu.Unlock()
	ds, e := s.enumerate()
	defer closeDevices(ds)
	if e != nil {
		return boardReply{}, e
	}
	d, e := uniqueDevice(ds, id)
	if e != nil {
		return boardReply{}, e
	}
	if d.Info.Kind != "键盘" || d.Board != c.Model || d.configure == nil {
		return boardReply{}, errors.New("此连接没有匹配的板载配置接口")
	}
	return d.configure(c)
}

var errBoardLayout = errors.New("设备布局或配置格式不符，请核对型号、连接方式与固件")

func sameBoardBytes(a, b []byte) error {
	if !bytes.Equal(a, b) {
		return errors.New("设备读回的数据与写入内容不一致")
	}
	return nil
}

func mappedSlot(m map[int]int, c boardCommand) (int, error) {
	slot, ok := m[c.Key]
	if !ok {
		return 0, errBoardLayout
	}
	if c.Model == "ak820" && c.Fn && slices.Contains([]int{1, 67, 92, 96, 103, 117}, slot) {
		return 0, errors.New("这个 Fn 组合由固件保留，请选择其他键")
	}
	return slot, nil
}
