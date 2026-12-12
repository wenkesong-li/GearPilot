package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// 0 表示设备没有提供这个参数，恢复时跳过。
type profileValues struct {
	X    int `json:"x"`
	Y    int `json:"y"`
	Rate int `json:"rate"`
}
type mouseProfile struct {
	profileValues
	Note    string `json:"note"`
	SavedAt string `json:"savedAt"`
}
type profileCommand struct {
	profileValues
	Note string `json:"note,omitempty"`
}
type profileHistory []mouseProfile

func valuesOf(d guiDevice) (v profileValues) {
	if d.DPI.Error == "" && d.DPI.X != nil && d.DPI.Y != nil {
		v.X, v.Y = *d.DPI.X, *d.DPI.Y
	}
	if d.Rate.Error == "" && d.Rate.Hz != nil {
		v.Rate = *d.Rate.Hz
	}
	return
}
func (v profileValues) valid() bool {
	return (v.X > 0 || v.Rate > 0) && (v.X == 0) == (v.Y == 0) && v.X >= 0 && v.X <= 65535 && v.Y >= 0 && v.Y <= 65535 && v.Rate >= 0 && v.Rate <= 8000
}
func validNote(note string) bool {
	return utf8.RuneCountInString(note) <= 80 && !strings.ContainsAny(note, "\r\n\x00")
}
func (h profileHistory) find(v profileValues) int {
	return slices.IndexFunc(h, func(p mouseProfile) bool { return p.profileValues == v })
}

// 不把设备路径、序列号或用户备注放进文件名。
func (s *guiService) profilePath(id string) string {
	return filepath.Join(s.profileDir, fmt.Sprintf("%x.json", sha256.Sum256([]byte(id))))
}
func (s *guiService) readHistory(id string) (profileHistory, error) {
	if s.profileDir == "" {
		return nil, errors.New("配置目录不可用")
	}
	b, err := os.ReadFile(s.profilePath(id))
	if errors.Is(err, os.ErrNotExist) {
		return profileHistory{}, nil
	}
	if err != nil {
		return nil, errors.New("无法读取本地配置历史")
	}
	var h profileHistory
	invalid := errors.New("配置历史格式异常，已保留原文件")
	if json.Unmarshal(b, &h) != nil || h == nil {
		return nil, invalid
	}
	for i, p := range h {
		if !p.valid() || !validNote(p.Note) || h[:i].find(p.profileValues) >= 0 {
			return nil, invalid
		}
		if _, err := time.Parse(time.RFC3339, p.SavedAt); err != nil {
			return nil, invalid
		}
	}
	return h, nil
}

func (s *guiService) writeHistory(id string, h profileHistory) error {
	// 仅淘汰未备注的旧记录。
	unnamed := 0
	h = slices.DeleteFunc(h, func(p mouseProfile) bool {
		if p.Note != "" {
			return false
		}
		unnamed++
		return unnamed > 30
	})
	b, err := json.Marshal(h)
	fail := errors.New("无法保存本地配置历史，请检查目录权限和磁盘空间")
	if err != nil || os.MkdirAll(s.profileDir, 0700) != nil {
		return fail
	}
	file, err := os.CreateTemp(s.profileDir, "profile-*.tmp")
	if err != nil {
		return fail
	}
	defer os.Remove(file.Name())
	_, err = file.Write(b)
	if closeErr := file.Close(); err != nil || closeErr != nil {
		return fail
	}
	if os.Rename(file.Name(), s.profilePath(id)) != nil {
		return fail
	}
	return nil
}

func (s *guiService) remember(id string, v profileValues, note *string) error {
	if !v.valid() {
		return errors.New("没有可保存的设备读数")
	}
	h, err := s.readHistory(id)
	if err != nil {
		return err
	}
	p := mouseProfile{profileValues: v, SavedAt: time.Now().Format(time.RFC3339)}
	if i := h.find(v); i >= 0 {
		p.Note = h[i].Note
		h = slices.Delete(h, i, i+1)
	}
	if note != nil {
		p.Note = strings.TrimSpace(*note)
	}
	return s.writeHistory(id, append(profileHistory{p}, h...))
}

func (s *guiService) editHistory(r desktopRequest) (profileHistory, error) {
	if err := s.begin(); err != nil {
		return nil, err
	}
	defer s.mu.Unlock()
	id := r.DeviceID
	h, err := s.readHistory(id)
	if err != nil || r.Action == "profiles" {
		return h, err
	}
	c := r.Profile
	switch r.Action {
	case "saveProfile":
		devices, err := s.enumerate()
		defer closeDevices(devices)
		if err != nil {
			return nil, errors.New("无法读取当前设备")
		}
		d, err := guiSelectDevice(devices, id)
		if err != nil {
			return nil, err
		}
		if valuesOf(guiReadDevice(d)) != c.profileValues {
			return nil, errors.New("设备读数已变化，请刷新后保存")
		}
		if err := s.remember(id, c.profileValues, &c.Note); err != nil {
			return nil, err
		}
	case "editProfile", "deleteProfile":
		i := h.find(c.profileValues)
		if i < 0 {
			return nil, errors.New("记录已变化，请重新打开配置历史")
		}
		if r.Action == "deleteProfile" {
			h = slices.Delete(h, i, i+1)
		} else {
			h[i].Note = strings.TrimSpace(c.Note)
		}
		if err := s.writeHistory(id, h); err != nil {
			return nil, err
		}
	default:
		return nil, errors.New("无效的配置操作")
	}
	return s.readHistory(id)
}

func (v profileValues) checkRestore(d guiDevice) error {
	current := valuesOf(d)
	caps := d.Capabilities
	if !v.valid() || d.Status != "online" {
		return errors.New("设备或配置不可用")
	}
	if v.X != 0 && (v.X != current.X || v.Y != current.Y) {
		allowed := slices.ContainsFunc(caps.DPIRanges, func(r guiDPIRange) bool {
			return r.Step > 0 && v.X >= r.Min && v.X <= r.Max && (v.X-r.Min)%r.Step == 0
		})
		if current.X == 0 || caps.DPIReadOnly || !allowed || (!caps.SeparateAxes && v.X != v.Y) {
			return errors.New("当前设备无法恢复该 DPI，未写入任何参数")
		}
	}
	if v.Rate != 0 && v.Rate != current.Rate && (current.Rate == 0 || caps.RateReadOnly || !slices.Contains(caps.PollRates, v.Rate)) {
		return errors.New("当前设备无法恢复该回报率，未写入任何参数")
	}
	return nil
}

// 恢复使用同一次枚举、同一个设备和服务锁，禁止两次写入之间切换目标。
func (s *guiService) restoreProfile(id string, target profileValues) (result guiMutation, err error) {
	if err = s.begin(); err != nil {
		return
	}
	var devices []device
	defer s.mu.Unlock()
	defer func() { closeDevices(devices) }()
	h, err := s.readHistory(id)
	if err != nil {
		return guiMutation{}, err
	}
	if h.find(target) < 0 {
		return guiMutation{}, errors.New("当前设备没有这条历史配置")
	}
	devices, err = s.enumerate()
	if err != nil {
		return guiMutation{}, fmt.Errorf("设备枚举失败：%w", err)
	}
	d, err := guiSelectDevice(devices, id)
	if err != nil {
		return guiMutation{}, err
	}
	before := guiReadDevice(d)
	if err := target.checkRestore(before); err != nil {
		return guiMutation{}, err
	}
	current := valuesOf(before)
	dpi := target.X > 0 && (target.X != current.X || target.Y != current.Y)
	rate := target.Rate > 0 && target.Rate != current.Rate
	if !dpi && !rate {
		return guiMutation{Device: before, Message: "设备已使用这组参数"}, nil
	}
	if err := s.remember(id, current, nil); err != nil {
		return guiMutation{}, fmt.Errorf("未能备份当前配置，已取消恢复：%w", err)
	}
	if dpi {
		actual, _, err := setMouseDPI(d, dpiValue{X: target.X, Y: target.Y})
		if err != nil {
			return guiMutation{}, fmt.Errorf("恢复 DPI 失败，未继续设置回报率：%w", err)
		}
		if actual.X != target.X || actual.Y != target.Y {
			return guiMutation{}, errors.New("DPI 读回不一致，未继续设置回报率，请刷新核对")
		}
	}
	if rate {
		actual, _, err := setMouseRate(d, target.Rate)
		if err == nil && actual != target.Rate {
			err = errors.New("回报率读回不一致")
		}
		if err != nil {
			if dpi {
				return guiMutation{}, fmt.Errorf("DPI 已恢复，回报率未确认，请刷新核对：%w", err)
			}
			return guiMutation{}, fmt.Errorf("恢复回报率失败：%w", err)
		}
	}
	after := guiReadDevice(d)
	got := valuesOf(after)
	if target.X != 0 && (got.X != target.X || got.Y != target.Y) || target.Rate != 0 && got.Rate != target.Rate {
		return guiMutation{}, errors.New("写入后未能确认完整配置，请刷新核对")
	}
	return s.recordResult(after, true, "已恢复配置并读回确认"), nil
}

func (s *guiService) recordResult(d guiDevice, changed bool, message string) guiMutation {
	if changed && s.profileDir != "" {
		if err := s.remember(d.ID, valuesOf(d), nil); err != nil {
			message += "。配置历史未更新：" + err.Error()
		}
	}
	return guiMutation{Device: d, Changed: changed, Message: message}
}

func (s *guiService) backupBeforeWrite(d device) error {
	if s.profileDir == "" {
		return nil
	}
	// 备份只需要 DPI 和回报率，避免每次写入前额外查询电量与充电状态。
	var before profileValues
	if dpi, _, err := readMouseDPI(d); err == nil && dpi.X > 0 && dpi.Y > 0 {
		before.X, before.Y = dpi.X, dpi.Y
	}
	if rate, _, err := readMouseRate(d); err == nil && rate > 0 {
		before.Rate = rate
	}
	return s.remember(d.ID, before, nil)
}
