package main

import "sort"

type stripRect struct{ left, top, right, bottom int32 }

func (r stripRect) width() int32  { return r.right - r.left }
func (r stripRect) height() int32 { return r.bottom - r.top }
func (r stripRect) overlaps(b stripRect) bool {
	return r.left < b.right && b.left < r.right && r.top < b.bottom && b.top < r.bottom
}

type stripSpace struct {
	bar      stripRect
	occupied []stripRect
	dpi      int32
	light    bool
}

func (s stripSpace) px(v int32) int32 { return (v*s.dpi + 48) / 96 }

type stripLayout struct {
	box           stripRect
	rows, columns int
}

// 优先完整展示。空间不足时压缩为两行或显示剩余台数，绝不挤占应用按钮。
func (s stripSpace) place(position string, count int) stripLayout {
	if position == "off" || count < 1 || s.dpi < 96 || s.bar.height() < s.px(20) || len(s.occupied) == 0 {
		return stripLayout{}
	}
	perColumn := 1
	if count > 1 && s.bar.height() >= s.px(36) {
		perColumn = 2
	}
	unit, margin := s.px(124), s.px(5)
	columns := (count + perColumn - 1) / perColumn
	want := int32(columns) * unit
	sort.Slice(s.occupied, func(i, j int) bool { return s.occupied[i].left < s.occupied[j].left })
	var best stripRect
	gap := func(left, right int32) {
		a, b := left+margin, right-margin
		width := b - a
		if width < s.px(84) {
			return
		}
		if position == "auto" {
			if min(width, want) < min(best.width(), want) {
				return
			}
		} else if position == "left" && best.width() != 0 {
			return
		}
		best = stripRect{a, s.bar.top, b, s.bar.bottom}
	}
	start := s.bar.left
	for _, r := range s.occupied {
		if r.width() <= 0 || r.height() <= 0 || !s.bar.overlaps(r) {
			continue
		}
		gap(start, r.left)
		start = max(start, r.right)
	}
	gap(start, s.bar.right)
	if best.width() <= 0 {
		return stripLayout{}
	}
	columns = min(columns, max(1, int(best.width()/s.px(100))))
	width := min(best.width(), int32(columns)*unit)
	if position == "left" {
		best.right = best.left + width
	} else {
		best.left = best.right - width
	}
	return stripLayout{best, perColumn, columns}
}
