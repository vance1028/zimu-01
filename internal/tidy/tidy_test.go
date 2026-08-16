package tidy_test

import (
	"strings"
	"testing"
	"time"

	"zimu/internal/errs"
	"zimu/internal/model"
	"zimu/internal/rules"
	"zimu/internal/tidy"
)

// ms turns a count of milliseconds into a stretch.
func ms(n int) time.Duration {
	return time.Duration(n) * time.Millisecond
}

// cue builds a cue from milliseconds, a speaker and lines.
func cue(index, startMS, endMS int, who string, lines ...string) model.Cue {
	return model.Cue{
		Index:   index,
		Start:   ms(startMS),
		End:     ms(endMS),
		Lines:   lines,
		Speaker: who,
	}
}

// sheet builds a sheet pinned to a fixed instant.
func sheet(id string, offset int, cues ...model.Cue) model.Sheet {
	return model.Sheet{
		ID:     id,
		Title:  id + " 稿",
		Lang:   "zh-CN",
		Anchor: time.Date(2026, 8, 16, 20, 0, 0, 0, time.FixedZone("CST", offset)),
		Cues:   cues,
	}
}

func TestRenumber(t *testing.T) {
	cues := []model.Cue{cue(7, 0, 1000, ""), cue(9, 2000, 3000, ""), cue(2, 4000, 5000, "")}
	tidy.Renumber(cues)
	for i, one := range cues {
		if one.Index != i+1 {
			t.Errorf("第 %d 位的序号是 %d，想要 %d", i, one.Index, i+1)
		}
	}
}

func TestSortPutsCuesInTimeOrderAndRenumbers(t *testing.T) {
	one := sheet("s", 8*3600,
		cue(1, 5000, 6000, "甲", "丙"),
		cue(2, 1000, 2000, "甲", "甲"),
		cue(3, 3000, 4000, "甲", "乙"),
	)
	after := tidy.Sort(one)
	want := []string{"甲", "乙", "丙"}
	for i, line := range want {
		if after.Cues[i].Lines[0] != line {
			t.Errorf("排序后第 %d 位是 %q，想要 %q", i, after.Cues[i].Lines[0], line)
		}
		if after.Cues[i].Index != i+1 {
			t.Errorf("排序后第 %d 位的序号是 %d", i, after.Cues[i].Index)
		}
	}
	if one.Cues[0].Lines[0] != "丙" {
		t.Error("排序动了原来的稿")
	}
}

func TestShift(t *testing.T) {
	one := sheet("s", 8*3600, cue(1, 1000, 3400, "甲", "甲"), cue(2, 5000, 6000, "甲", "乙"))
	after := tidy.Shift(one, ms(1500))
	if after.Cues[0].Start != ms(2500) || after.Cues[0].End != ms(4900) {
		t.Errorf("平移后第一条是 %v/%v", after.Cues[0].Start, after.Cues[0].End)
	}
	if after.Cues[0].Hold() != one.Cues[0].Hold() {
		t.Error("平移不该改动停留时长")
	}
	back := tidy.Shift(one, ms(-2000))
	if back.Cues[0].Start != 0 {
		t.Errorf("往前推过头应当停在 0，得到 %v", back.Cues[0].Start)
	}
	if back.Cues[0].Hold() != one.Cues[0].Hold() {
		t.Error("推到头也不该改动停留时长")
	}
}

func TestClampBringsHoldsInsideTheLimits(t *testing.T) {
	one := sheet("s", 8*3600,
		cue(1, 0, 300, "甲", "太短"),
		cue(2, 5000, 20000, "甲", "太长"),
		cue(3, 30000, 30000, "甲", "倒挂"),
	)
	after := tidy.Clamp(one)
	floor := ms(rules.HoldFloorMS)
	ceil := ms(rules.HoldCeilMS)
	for _, c := range after.Cues {
		if c.Hold() < floor || c.Hold() > ceil {
			t.Errorf("第 %d 条整理后停留 %v，不在 %v 与 %v 之间", c.Index, c.Hold(), floor, ceil)
		}
	}
}

func TestClampPullsOverlapsApart(t *testing.T) {
	one := sheet("s", 8*3600,
		cue(1, 1000, 5000, "甲", "前"),
		cue(2, 3000, 4000, "甲", "压上来"),
		cue(3, 3500, 9000, "甲", "也压上来"),
	)
	if len(tidy.Overlaps(one)) == 0 {
		t.Fatal("这份稿本来就该有重叠")
	}
	after := tidy.Clamp(one)
	if got := tidy.Overlaps(after); len(got) != 0 {
		t.Errorf("整理后还有 %d 处重叠", len(got))
	}
	for i := 1; i < len(after.Cues); i++ {
		gap := after.Cues[i].Start - after.Cues[i-1].End
		if gap < tidy.MinGap {
			t.Errorf("第 %d 条与第 %d 条只隔了 %v，不足 %v", i, i+1, gap, tidy.MinGap)
		}
	}
}

func TestFoldJoinsNeighboursThatBelongTogether(t *testing.T) {
	one := sheet("s", 8*3600,
		cue(1, 1000, 3400, "解说", "欢迎收看本期节目"),
		cue(2, 3600, 5000, "解说", "今天去看雪"),
	)
	after := tidy.Fold(one, tidy.MinGap*4)
	if after.Len() != 1 {
		t.Fatalf("折过之后有 %d 条，想要 1 条", after.Len())
	}
	if len(after.Cues[0].Lines) != 2 {
		t.Errorf("折过之后有 %d 行", len(after.Cues[0].Lines))
	}
	if after.Cues[0].End != ms(5000) {
		t.Errorf("折过之后结束在 %v，想要 5s", after.Cues[0].End)
	}
}

func TestFoldRefusesWhatDoesNotBelongTogether(t *testing.T) {
	cases := map[string]model.Sheet{
		"说话人不同": sheet("s", 8*3600,
			cue(1, 1000, 3000, "解说", "甲"),
			cue(2, 3200, 4000, "牧民", "乙")),
		"隔得太远": sheet("s", 8*3600,
			cue(1, 1000, 3000, "解说", "甲"),
			cue(2, 9000, 10000, "解说", "乙")),
		"行数会超": sheet("s", 8*3600,
			cue(1, 1000, 3000, "解说", "甲", "乙"),
			cue(2, 3200, 4000, "解说", "丙")),
		"宽度会超": sheet("s", 8*3600,
			cue(1, 1000, 3000, "解说", "甲"),
			cue(2, 3200, 4000, "解说", "这一行写得实在是太长了一些")),
		"压在一起": sheet("s", 8*3600,
			cue(1, 1000, 5000, "解说", "甲"),
			cue(2, 3000, 4000, "解说", "乙")),
	}
	for what, one := range cases {
		after := tidy.Fold(one, tidy.MinGap*4)
		if after.Len() != 2 {
			t.Errorf("%s 的两条被折成了 %d 条", what, after.Len())
		}
	}
}

func TestFoldTakesInARunOfFragments(t *testing.T) {
	one := sheet("s", 8*3600,
		cue(1, 1000, 2000, "解说", "一"),
		cue(2, 2200, 3000, "解说", "二"),
		cue(3, 3200, 4000, "解说", "三"),
	)
	after := tidy.Fold(one, tidy.MinGap*4)
	// 每条一行，限值两行，所以前两条并起来之后第三条并不进去。
	if after.Len() != 2 {
		t.Fatalf("折过之后有 %d 条，想要 2 条", after.Len())
	}
	if len(after.Cues[0].Lines) != 2 || after.Cues[0].Lines[1] != "二" {
		t.Errorf("第一条折出 %v", after.Cues[0].Lines)
	}
}

func TestReflowBreaksWideLines(t *testing.T) {
	one := sheet("s", 8*3600, cue(1, 0, 5000, "解说", "这一行写得实在是太长了一些"))
	after := tidy.Reflow(one)
	if len(after.Cues[0].Lines) != 2 {
		t.Fatalf("拆成 %d 行：%v", len(after.Cues[0].Lines), after.Cues[0].Lines)
	}
	if after.Cues[0].Widest() > rules.LineCells {
		t.Errorf("拆过之后还有 %d 格宽的一行", after.Cues[0].Widest())
	}
	if strings.Join(after.Cues[0].Lines, "") != "这一行写得实在是太长了一些" {
		t.Errorf("拆行丢了字：%v", after.Cues[0].Lines)
	}
}

func TestGaps(t *testing.T) {
	one := sheet("s", 8*3600,
		cue(1, 1000, 3000, "甲", "一"),
		cue(2, 3400, 4000, "甲", "二"),
		cue(3, 3800, 6000, "甲", "三"),
	)
	all := tidy.Gaps(one)
	if len(all) != 2 {
		t.Fatalf("间隔有 %d 处，想要 2 处", len(all))
	}
	if all[0].Space != ms(400) {
		t.Errorf("第一处间隔是 %v，想要 0.4s", all[0].Space)
	}
	if !all[1].Overlap() {
		t.Error("第二处应当算重叠")
	}
	if got := tidy.Overlaps(one); len(got) != 1 {
		t.Errorf("重叠有 %d 处，想要 1 处", len(got))
	}
}

func TestGapsOnASingleCue(t *testing.T) {
	one := sheet("s", 8*3600, cue(1, 0, 1000, "甲", "一"))
	if got := tidy.Gaps(one); len(got) != 0 {
		t.Errorf("只有一条时不该有间隔，得到 %d 处", len(got))
	}
}

func TestLongestAndWidest(t *testing.T) {
	one := sheet("s", 8*3600,
		cue(1, 0, 1000, "甲", "短"),
		cue(2, 2000, 11000, "甲", "很久"),
		cue(3, 12000, 13000, "甲", "这一行写得实在是太长了一些"),
	)
	best, hold := tidy.Longest(one)
	if best.Index != 2 || hold != ms(9000) {
		t.Errorf("最久是第 %d 条 %v", best.Index, hold)
	}
	wide, cells := tidy.Widest(one)
	if wide.Index != 3 || cells != 26 {
		t.Errorf("最宽是第 %d 条 %d 格", wide.Index, cells)
	}
	empty := sheet("s", 8*3600)
	if _, hold := tidy.Longest(empty); hold != 0 {
		t.Errorf("空稿的最久应当是 0，得到 %v", hold)
	}
	if _, cells := tidy.Widest(empty); cells != 0 {
		t.Errorf("空稿的最宽应当是 0，得到 %d", cells)
	}
}

func TestAllLeavesNothingOverTheHoldLimits(t *testing.T) {
	one := sheet("s", 8*3600,
		cue(3, 30000, 30000, "解说", "倒挂"),
		cue(1, 1000, 3400, "解说", "欢迎收看本期节目"),
		cue(2, 3600, 5000, "解说", "今天去看雪"),
		cue(4, 40000, 60000, "解说", "这一行写得实在是太长了一些"),
	)
	after := tidy.All(one)
	for _, c := range after.Cues {
		if c.Hold() < ms(rules.HoldFloorMS) || c.Hold() > ms(rules.HoldCeilMS) {
			t.Errorf("第 %d 条整理后停留 %v", c.Index, c.Hold())
		}
		if c.Widest() > rules.LineCells {
			t.Errorf("第 %d 条整理后还有 %d 格宽的一行", c.Index, c.Widest())
		}
	}
	if len(tidy.Overlaps(after)) != 0 {
		t.Error("整理后不该还有重叠")
	}
}

func TestJoinNeedsTheSameAnchor(t *testing.T) {
	a := sheet("a", 8*3600, cue(1, 1000, 3000, "甲", "一"))
	// 同一时刻的另一种写法。
	b := a.Clone()
	b.ID = "b"
	b.Anchor = a.Anchor.UTC()
	b.Cues = []model.Cue{cue(1, 5000, 7000, "甲", "二")}

	merged, err := tidy.Join(a, b)
	if err != nil {
		t.Fatalf("同一时刻的两份稿应当能合并：%v", err)
	}
	if merged.Len() != 2 {
		t.Errorf("合并出 %d 条，想要 2 条", merged.Len())
	}
	if merged.ID != "a+b" {
		t.Errorf("合并后的编号是 %q", merged.ID)
	}

	other := a.Clone()
	other.ID = "c"
	other.Anchor = a.Anchor.Add(24 * time.Hour)
	if _, err := tidy.Join(a, other); err == nil {
		t.Fatal("基准时刻不同的两份稿不该合并")
	} else if errs.CodeOf(err) != errs.CodeRule {
		t.Errorf("拒绝合并的码是 %s，想要 RULE", errs.CodeOf(err))
	}
}
