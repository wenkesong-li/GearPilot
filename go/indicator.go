package main

import (
	"fmt"
	"strings"
	"unicode/utf16"
)

// 用快照顺序编号，切换当前鼠标时同名设备的序号不变。
type indicatorRow struct {
	id, name, short, value string
	percent                int // -1 表示没有有效的百分比
	charging               bool
}

func shortModel(name string) string {
	if i := strings.Index(name, "(GPW"); i >= 0 && strings.HasSuffix(name, ")") {
		return name[i+1 : len(name)-1]
	}
	if strings.HasPrefix(name, "CHERRY ") {
		return strings.TrimSuffix(strings.TrimSuffix(strings.TrimPrefix(name, "CHERRY "), " Wireless"), " TKL")
	}
	short, _, _ := strings.Cut(name, " · ")
	if brand, model, ok := strings.Cut(short, " "); ok {
		switch strings.ToLower(brand) {
		case "雷神", "thunderobot", "wobkey", "雷蛇", "罗技", "迈从", "lamzu", "vgn", "vxe", "atk", "razer", "mchose", "logitech", "steelseries":
			return strings.TrimPrefix(model, "蜻蜓 ")
		}
	}
	return short
}

func (m *batteryMonitor) indicators() []indicatorRow {
	var rows []indicatorRow
	count, seen := map[string]int{}, map[string]int{}
	for _, d := range m.devices {
		if d.ID != "" && d.Status != "identified" {
			count[shortModel(strings.Join(strings.Fields(d.Name), " "))]++
		}
	}
	selected := -1
	for _, d := range m.devices {
		if d.ID == "" || d.Status == "identified" {
			continue
		}
		name := strings.Join(strings.Fields(d.Name), " ")
		short := shortModel(name)
		if count[short] > 1 {
			seen[short]++
			n := fmt.Sprintf(" #%d", seen[short])
			name += n
			short = n[1:] + " " + short
		}
		r := indicatorRow{id: d.ID, name: name, short: short, value: "电量未知", percent: -1}
		b := d.Battery
		if d.Status != "online" {
			r.value = "暂不可用"
		} else {
			if b.Percent != nil && *b.Percent >= 0 && *b.Percent <= 100 {
				r.percent = *b.Percent
				r.value = fmt.Sprintf("%d%%", r.percent)
			} else if b.Level != "" {
				r.value = b.Level
			}
			r.charging = b.Charging != nil && *b.Charging
		}
		if r.id == m.selected {
			selected = len(rows)
		}
		rows = append(rows, r)
	}
	if selected > 0 {
		r := rows[selected]
		copy(rows[1:], rows[:selected])
		rows[0] = r
	}
	return rows
}

func (r indicatorRow) detail() string {
	if r.charging {
		return r.value + " · 充电中"
	}
	return r.value
}

func (r indicatorRow) compact() string {
	if r.percent < 0 && (r.value == "电量未知" || r.value == "暂不可用") {
		return "—"
	}
	return strings.TrimPrefix(r.value, "电量")
}

// 缩略图被系统策略关闭时，窗口标题仍能标出多只鼠标。
func indicatorTitle(rows []indicatorRow) string {
	var parts []string
	for _, r := range rows[:min(len(rows), 3)] {
		parts = append(parts, utf16Clip(r.short, 14)+" "+r.compact())
	}
	if len(rows) > 3 {
		parts = append(parts, fmt.Sprintf("+%d", len(rows)-3))
	}
	return strings.Join(append(parts, "GearPilot"), " · ")
}

func utf16Clip(s string, limit int) string {
	units := utf16.Encode([]rune(s))
	if len(units) <= limit {
		return s
	}
	if limit < 1 {
		return ""
	}
	end := limit - 1
	if end > 0 && utf16.IsSurrogate(rune(units[end-1])) && units[end-1] < 0xdc00 {
		end--
	}
	return string(utf16.Decode(units[:end])) + "…"
}

// NOTIFYICONDATAW 的 szTip 含终止符共 128 个 UTF-16 单元。
func indicatorTip(rows []indicatorRow) string {
	if len(rows) == 0 {
		return "GearPilot · 未连接"
	}
	n := min(len(rows), 6)
	lines := make([]string, 0, n+1)
	available := 127
	if n < len(rows) {
		available -= 10
	}
	for _, r := range rows[:n] {
		name := r.name
		if len(rows) > 3 || strings.HasPrefix(r.short, "#") {
			name = r.short
		}
		detail := utf16Clip(r.detail(), 11)
		budget := available/n - 4 - len(utf16.Encode([]rune(detail)))
		if len(utf16.Encode([]rune(name))) > budget {
			name = r.short
		}
		lines = append(lines, utf16Clip(name, budget)+" · "+detail)
	}
	if n < len(rows) {
		lines = append(lines, fmt.Sprintf("另有 %d 台", len(rows)-n))
	}
	return utf16Clip(strings.Join(lines, "\n"), 127)
}
