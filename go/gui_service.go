package main

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var (
	errGUIBusy   = errors.New("正在读取或设置设备，请等待当前操作完成")
	errGUIClosed = errors.New("窗口正在关闭，已停止接收设备请求")
)

type selectionChange struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type guiSnapshot struct {
	Resolved  *selectionChange `json:"resolved,omitempty"`
	Version   string           `json:"version"`
	ScannedAt string           `json:"scannedAt"`
	Devices   []guiDevice      `json:"devices"`
}
type guiDevice struct {
	pairingID    string
	Board        string          `json:"board,omitempty"`
	Kind         string          `json:"kind"`
	ID           string          `json:"id"`
	Name         string          `json:"name"`
	Vendor       string          `json:"vendor"`
	Connection   string          `json:"connection"`
	VID          uint16          `json:"vid"`
	PID          uint16          `json:"pid"`
	Status       string          `json:"status"`
	Battery      guiBattery      `json:"battery"`
	DPI          guiDPI          `json:"dpi"`
	Rate         guiRate         `json:"rate"`
	Capabilities guiCapabilities `json:"capabilities"`
	Notes        []string        `json:"notes"`
}
type guiBattery struct {
	Percent    *int   `json:"percent"`
	Level      string `json:"level"`
	VoltageMV  *int   `json:"voltageMV"`
	Charging   *bool  `json:"charging"`
	ChargeText string `json:"chargeText"`
	Error      string `json:"error"`
}
type guiDPI struct {
	X     *int   `json:"x"`
	Y     *int   `json:"y"`
	Error string `json:"error"`
}
type guiRate struct {
	Hz    *int   `json:"hz"`
	Error string `json:"error"`
}
type guiDPIRange struct {
	Min  int `json:"min"`
	Max  int `json:"max"`
	Step int `json:"step"`
}
type guiCapabilities struct {
	DPIStages     []int         `json:"dpiStages,omitempty"`
	ControlMode   string        `json:"controlMode,omitempty"`
	Battery       bool          `json:"battery"`
	DPIRanges     []guiDPIRange `json:"dpiRanges"`
	SeparateAxes  bool          `json:"separateAxes"`
	PollRates     []int         `json:"pollRates"`
	DPIReadOnly   bool          `json:"dpiReadOnly"`
	RateReadOnly  bool          `json:"rateReadOnly"`
	BatteryReason string        `json:"batteryReason"`
	DPIReason     string        `json:"dpiReason"`
	RateReason    string        `json:"rateReason"`
}
type guiMutation struct {
	Message string    `json:"message"`
	Changed bool      `json:"changed"`
	Device  guiDevice `json:"device"`
}

// 服务只保留枚举入口，不持有设备句柄；每个请求负责关闭自己的完整枚举结果。
type guiService struct {
	profileDir string
	enumerate  func() ([]device, error)
	mu         sync.Mutex
	closed     atomic.Bool
}

func newGUIService(enumerate func() ([]device, error)) *guiService {
	return &guiService{enumerate: enumerate}
}

func (s *guiService) begin() error {
	if s.closed.Load() {
		return errGUIClosed
	}
	if !s.mu.TryLock() {
		if s.closed.Load() {
			return errGUIClosed
		}
		return errGUIBusy
	}
	if s.closed.Load() {
		s.mu.Unlock()
		return errGUIClosed
	}
	if s.enumerate == nil {
		s.mu.Unlock()
		return errors.New("设备枚举服务不可用")
	}
	return nil
}

// 先停止接收请求，再等待已接受操作完成；句柄关闭发生在操作释放mu之前。
func (s *guiService) Close() { s.closed.Store(true); s.mu.Lock(); s.mu.Unlock() }

func (s *guiService) Scan() (snapshot guiSnapshot, err error) {
	var devices []device
	if err := s.begin(); err != nil {
		return guiSnapshot{}, err
	}
	defer s.mu.Unlock()
	defer func() { closeDevices(devices) }()
	devices, err = s.enumerate()
	if err != nil {
		return guiSnapshot{}, fmt.Errorf("设备枚举失败：%w", err)
	}
	snapshot = guiSnapshot{Version: version, Devices: make([]guiDevice, 0, len(devices))}
	for _, d := range devices {
		snapshot.Devices = append(snapshot.Devices, guiReadDevice(d))
	}
	snapshot.ScannedAt = time.Now().Format(time.RFC3339)
	return snapshot, nil
}

func uniqueDevice(devices []device, id string) (device, error) {
	if strings.TrimSpace(id) == "" {
		return device{}, errors.New("必须指定完整设备 ID，未执行设置")
	}
	var selected device
	matches := 0
	for _, d := range devices {
		if d.ID == id {
			selected = d
			matches++
		}
	}
	if matches == 0 {
		return device{}, errors.New("所选设备已断开或身份已变化，请刷新后重新选择；未执行设置")
	}
	if matches > 1 {
		return device{}, errors.New("设备 ID 不唯一，请重新扫描；未执行设置")
	}
	return selected, nil
}

func guiSelectDevice(devices []device, id string) (device, error) {
	selected, err := uniqueDevice(devices, id)
	if err != nil {
		return device{}, err
	}
	if selected.Info.Kind == "键盘" {
		return device{}, errors.New(keyboardReadOnly)
	}
	return selected, nil
}

func (s *guiService) SetDPI(id string, x, y int) (result guiMutation, err error) {
	var devices []device
	if err := s.begin(); err != nil {
		return guiMutation{}, err
	}
	defer s.mu.Unlock()
	defer func() { closeDevices(devices) }()
	if strings.TrimSpace(id) == "" {
		return guiMutation{}, errors.New("必须指定完整设备 ID，未执行设置")
	}
	devices, err = s.enumerate()
	if err != nil {
		return guiMutation{}, fmt.Errorf("设备枚举失败：%w", err)
	}
	d, err := guiSelectDevice(devices, id)
	if err != nil {
		return guiMutation{}, err
	}
	backupErr := s.backupBeforeWrite(d)
	actual, changed, err := setMouseDPI(d, dpiValue{X: x, Y: y})
	if err != nil {
		return guiMutation{}, fmt.Errorf("DPI 设置失败：%w", err)
	}
	message := fmt.Sprintf("DPI 读回确认：X %d / Y %d", actual.X, actual.Y)
	if !changed {
		message = fmt.Sprintf("当前 DPI 已为 X %d / Y %d，无需写入", actual.X, actual.Y)
	}
	if changed && backupErr != nil {
		message += "。原配置未备份：" + backupErr.Error()
	}
	return s.recordResult(guiReadDevice(d), changed, message), nil
}

func (s *guiService) SetRate(id string, rate int) (result guiMutation, err error) {
	var devices []device
	if err := s.begin(); err != nil {
		return guiMutation{}, err
	}
	defer s.mu.Unlock()
	defer func() { closeDevices(devices) }()
	if strings.TrimSpace(id) == "" {
		return guiMutation{}, errors.New("必须指定完整设备 ID，未执行设置")
	}
	devices, err = s.enumerate()
	if err != nil {
		return guiMutation{}, fmt.Errorf("设备枚举失败：%w", err)
	}
	d, err := guiSelectDevice(devices, id)
	if err != nil {
		return guiMutation{}, err
	}
	backupErr := s.backupBeforeWrite(d)
	actual, changed, err := setMouseRate(d, rate)
	if err != nil {
		return guiMutation{}, fmt.Errorf("回报率设置失败：%w", err)
	}
	message := fmt.Sprintf("回报率读回确认：%d Hz", actual)
	if !changed {
		message = fmt.Sprintf("当前回报率已为 %d Hz，无需写入", actual)
	}
	if changed && backupErr != nil {
		message += "。原配置未备份：" + backupErr.Error()
	}
	return s.recordResult(guiReadDevice(d), changed, message), nil
}

func guiError(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
func guiInt(value int) *int { return &value }

func guiReadDevice(d device) guiDevice {
	kind := "mouse"
	var r deviceResult
	if d.Info.Kind == "键盘" {
		kind = "keyboard"
		r.Reading, r.Err = readDevice(d)
	} else {
		r = readMouse(d)
	}
	f := deviceFeatures(d)
	if d.systemPower != nil && (r.Err != nil || !f.Battery || r.Reading.PercentUnknown) {
		f.Battery, f.BatteryReason = true, ""
		r.Reading.Percent, r.Reading.PercentUnknown, r.Err = d.systemPower.Percent, false, nil
		f.Notes = append(f.Notes, "电量来自 Windows 蓝牙设备属性。")
	}
	if kind == "keyboard" {
		// 键盘不参与鼠标的写入、同步和配置历史，即使共享接收器或报告接口。
		f = mouseFeatures{Battery: f.Battery, BatteryReason: f.BatteryReason, DiscoveryFailed: f.DiscoveryFailed,
			DPIReadOnly: true, RateReadOnly: true, Notes: f.Notes}
	}
	cap := guiCapabilities{DPIStages: f.DPIStages, ControlMode: f.ControlMode, Battery: f.Battery, DPIRanges: make([]guiDPIRange, 0, len(f.DPIRanges)), SeparateAxes: f.SeparateAxes, PollRates: append([]int{}, f.PollRates...), DPIReadOnly: f.DPIReadOnly, RateReadOnly: f.RateReadOnly, BatteryReason: f.BatteryReason, DPIReason: f.DPIReason, RateReason: f.RateReason}
	for _, v := range f.DPIRanges {
		cap.DPIRanges = append(cap.DPIRanges, guiDPIRange{v.Min, v.Max, v.Step})
	}
	result := guiDevice{pairingID: d.pairingID, Kind: kind, ID: d.ID, Name: deviceName(d), Vendor: "razer", Connection: d.Info.Connection, VID: deviceVID(d), PID: d.PID, Status: "identified", Capabilities: cap, Notes: append([]string{}, f.Notes...)}
	if kind == "keyboard" && d.configure != nil {
		result.Board = d.Board
	}
	if d.Vendor != "" {
		result.Vendor = d.Vendor
	} else if result.VID == 0x046d {
		result.Vendor = "logitech"
	} else if result.VID == steelVID {
		result.Vendor = "steelseries"
	} else if result.VID == mchoseVID {
		result.Vendor = "mchose"
	}
	result.Battery.Error = guiError(r.Err)
	if r.Err == errUnsupported && f.BatteryReason != "" {
		result.Battery.Error = f.BatteryReason
	}
	if r.Err == nil {
		result.Battery.Level = r.Reading.Level
		result.Battery.ChargeText = r.Reading.ChargeText
		if !r.Reading.PercentUnknown {
			if r.Reading.Percent >= 0 && r.Reading.Percent <= 100 {
				result.Battery.Percent = guiInt(r.Reading.Percent)
			} else {
				result.Battery.Error = "设备返回的电量百分比超出 0..100"
			}
		}
		if r.Reading.VoltageMV > 0 {
			result.Battery.VoltageMV = guiInt(r.Reading.VoltageMV)
		}
		if r.Reading.ChargeError != nil {
			result.Battery.Error = guiError(r.Reading.ChargeError)
		} else if r.Reading.ChargeKnown {
			charging := r.Reading.Charging
			result.Battery.Charging = &charging
		}
	}
	result.DPI.Error = guiError(r.DPIErr)
	if r.DPIErr == nil && r.DPI.X > 0 && r.DPI.Y > 0 {
		result.DPI.X = guiInt(r.DPI.X)
		result.DPI.Y = guiInt(r.DPI.Y)
	}
	result.Rate.Error = guiError(r.RateErr)
	if r.RateErr == nil && r.Rate > 0 {
		result.Rate.Hz = guiInt(r.Rate)
	}
	if d.AccessError != nil {
		result.Notes = append(result.Notes, d.AccessError.Error())
	}
	hasCapability := f.Battery || len(f.DPIRanges) > 0 || len(f.PollRates) > 0
	if hasCapability || f.DiscoveryFailed || d.AccessError != nil {
		result.Status = "unavailable"
	}
	if result.Board != "" || (f.Battery && r.Err == nil) || (result.DPI.X != nil) || (result.Rate.Hz != nil) {
		result.Status = "online"
	} else if result.Status == "unavailable" {
		result.Capabilities.DPIReadOnly, result.Capabilities.RateReadOnly = true, true
		result.Capabilities.ControlMode = ""
	}
	return result
}
