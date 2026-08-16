package model_test

import (
	"testing"
	"time"

	"zimu/internal/model"
)

// cue builds a cue from milliseconds, so the tests read like the sheet does.
func cue(index, startMS, endMS int, lines ...string) model.Cue {
	return model.Cue{
		Index: index,
		Start: time.Duration(startMS) * time.Millisecond,
		End:   time.Duration(endMS) * time.Millisecond,
		Lines: lines,
	}
}

func TestHold(t *testing.T) {
	if got := cue(1, 1000, 3400, "x").Hold(); got != 2400*time.Millisecond {
		t.Errorf("停留是 %v，想要 2.4s", got)
	}
	if got := cue(1, 1000, 1000, "x").Hold(); got != 0 {
		t.Errorf("首尾相同时停留应当是 0，得到 %v", got)
	}
	if got := cue(1, 3000, 1000, "x").Hold(); got != 0 {
		t.Errorf("倒挂时停留应当是 0，得到 %v", got)
	}
}

func TestRowsIgnoresBlankLines(t *testing.T) {
	if got := cue(1, 0, 1000, "一", "", "二", "   ").Rows(); got != 2 {
		t.Errorf("行数是 %d，想要 2", got)
	}
	if got := cue(1, 0, 1000).Rows(); got != 0 {
		t.Errorf("没有行时行数是 %d，想要 0", got)
	}
}

func TestWidestAndCells(t *testing.T) {
	one := cue(1, 0, 1000, "短", "长一点的一行")
	if got := one.Widest(); got != 12 {
		t.Errorf("最宽是 %d，想要 12", got)
	}
	if got := one.Cells(); got != 14 {
		t.Errorf("宽度合计是 %d，想要 14", got)
	}
}

func TestText(t *testing.T) {
	one := cue(1, 0, 1000, "<i>第一行</i>", "", "第二行")
	if got := one.Text(); got != "第一行 第二行" {
		t.Errorf("正文是 %q，想要 %q", got, "第一行 第二行")
	}
}

func TestRateIsTenthsOfACellPerSecond(t *testing.T) {
	// 44 格 / 2 秒 = 22 格每秒 = 220 十分之一。
	fast := cue(9, 30000, 32000, "山脚下的草原开始返青了", "羊群顺着水沟慢慢散开来")
	if got := fast.Rate(); got != 220 {
		t.Errorf("语速是 %d，想要 220", got)
	}
	// 停留为零的一条没有语速可算。
	if got := cue(5, 15200, 15200, "时间码写错了").Rate(); got != 0 {
		t.Errorf("停留为零时语速应当是 0，得到 %d", got)
	}
}

func TestCloneIsDeep(t *testing.T) {
	one := cue(1, 0, 1000, "原文")
	copy := one.Clone()
	copy.Lines[0] = "改过"
	if one.Lines[0] != "原文" {
		t.Error("复制过的一条改了行，原来的一条也跟着变了")
	}
}

// sheet builds a small sheet pinned to a fixed instant.
func sheet(id string, offset int, cues ...model.Cue) model.Sheet {
	return model.Sheet{
		ID:     id,
		Title:  id + " 稿",
		Lang:   "zh-CN",
		Anchor: time.Date(2026, 8, 16, 20, 0, 0, 0, time.FixedZone("CST", offset)),
		Cues:   cues,
	}
}

func TestSheetCounts(t *testing.T) {
	one := sheet("a", 8*3600,
		cue(1, 1000, 3000, "甲"),
		cue(2, 4000, 5000, "乙"),
		cue(3, 6000, 6000, "丙"),
	)
	if one.Len() != 3 {
		t.Errorf("条数是 %d，想要 3", one.Len())
	}
	if got := one.Runtime(); got != 6000*time.Millisecond {
		t.Errorf("片长是 %v，想要 6s", got)
	}
	if got := one.Hold(); got != 3000*time.Millisecond {
		t.Errorf("在屏总时长是 %v，想要 3s", got)
	}
}

func TestFind(t *testing.T) {
	one := sheet("a", 8*3600, cue(1, 0, 1000, "甲"), cue(7, 2000, 3000, "乙"))
	if got, ok := one.Find(7); !ok || got.Lines[0] != "乙" {
		t.Errorf("按序号找第 7 条得到 %v/%v", got, ok)
	}
	if _, ok := one.Find(4); ok {
		t.Error("不存在的序号不应当找到")
	}
}

func TestSheetCloneIsDeep(t *testing.T) {
	one := sheet("a", 8*3600, cue(1, 0, 1000, "原文"))
	copy := one.Clone()
	copy.Cues[0].Lines[0] = "改过"
	if one.Cues[0].Lines[0] != "原文" {
		t.Error("复制过的稿改了行，原来的稿也跟着变了")
	}
}

func TestAnchorText(t *testing.T) {
	one := sheet("a", 8*3600)
	if got, want := one.AnchorText(), "2026-08-16 20:00:00 +08:00"; got != want {
		t.Errorf("基准写成 %q，想要 %q", got, want)
	}
}

func TestSortCuesIsStableAndTotal(t *testing.T) {
	cues := []model.Cue{
		cue(3, 5000, 6000, "丙"),
		cue(1, 1000, 2000, "甲"),
		cue(4, 5000, 5500, "丁"),
		cue(2, 1000, 2000, "乙"),
	}
	model.SortCues(cues)
	want := []int{1, 2, 4, 3}
	for i, index := range want {
		if cues[i].Index != index {
			t.Errorf("排序后第 %d 位是第 %d 条，想要第 %d 条", i, cues[i].Index, index)
		}
	}
}
