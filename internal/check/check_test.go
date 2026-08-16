package check_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"zimu/internal/check"
	"zimu/internal/errs"
	"zimu/internal/model"
	"zimu/internal/rules"
)

// cue builds a cue from milliseconds and lines.
func cue(index, startMS, endMS int, lines ...string) model.Cue {
	return model.Cue{
		Index: index,
		Start: time.Duration(startMS) * time.Millisecond,
		End:   time.Duration(endMS) * time.Millisecond,
		Lines: lines,
	}
}

// sheet builds a sheet out of cues.
func sheet(id string, cues ...model.Cue) model.Sheet {
	return model.Sheet{
		ID:     id,
		Title:  id + " 稿",
		Lang:   "zh-CN",
		Anchor: time.Date(2026, 8, 16, 20, 0, 0, 0, time.FixedZone("CST", 8*3600)),
		Cues:   cues,
	}
}

// Cues the whole package leans on, each one over a known set of lines.
var (
	clean = cue(1, 0, 3000, "牧民把羊群赶上了山")
	rows  = cue(2, 0, 3000, "第一行注解", "第二行注解", "第三行注解")
	long  = cue(3, 0, 9000, "雪线以上是另一个世界")
	order = cue(4, 15200, 15200, "时间码写错了")
	pile  = cue(5, 30000, 32000, "山脚下的草原开始返青了", "羊群顺着水沟慢慢散开来")
)

func TestCueOnACleanCue(t *testing.T) {
	one := took(t, "校对干净的一条", func() check.Trouble { return check.Cue(clean) })
	if !one.Clean() {
		t.Errorf("干净的一条被判出 %v", one.RuleIDs())
	}
	if one.Err != nil {
		t.Errorf("干净的一条不该带失败，得到 %v", one.Err)
	}
	if len(check.Reachable(one.Err)) != 0 {
		t.Error("空失败不该追出任何规则")
	}
}

func TestCueNotesFollowTheRuleOrder(t *testing.T) {
	one := took(t, "校对又宽又快的一条", func() check.Trouble { return check.Cue(pile) })
	want := []string{rules.IDWide, rules.IDFast, rules.IDPile}
	got := one.RuleIDs()
	if len(got) != len(want) {
		t.Fatalf("判出 %v，想要 %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("第 %d 条是 %s，想要 %s", i, got[i], want[i])
		}
	}
}

func TestNoteLine(t *testing.T) {
	one := took(t, "校对行数过多的一条", func() check.Trouble { return check.Cue(rows) })
	if len(one.Notes) != 1 {
		t.Fatalf("判出 %v", one.RuleIDs())
	}
	if got, want := one.Notes[0].Line(), "R-ROWS 行数过多 实测 3 行 限值 2"; got != want {
		t.Errorf("印出来是 %q，想要 %q", got, want)
	}
}

func TestSheetAndDirty(t *testing.T) {
	one := sheet("s", clean, rows, long, order, pile)
	all := took(t, "校对整稿", func() []check.Trouble { return check.Sheet(one) })
	if len(all) != 5 {
		t.Fatalf("校对结果有 %d 条，想要 5 条", len(all))
	}
	if !all[0].Clean() {
		t.Error("第一条应当是干净的")
	}
	dirty := took(t, "挑出不合规的", func() []check.Trouble { return check.Dirty(one) })
	if len(dirty) != 4 {
		t.Fatalf("不合规的有 %d 条，想要 4 条", len(dirty))
	}
	for _, d := range dirty {
		if d.Clean() {
			t.Errorf("第 %d 条不该出现在不合规名单里", d.Index)
		}
	}
}

func TestTally(t *testing.T) {
	one := sheet("s", clean, rows, long, order, pile)
	board := took(t, "统计", func() check.Board { return check.Tally(one) })
	if board.Cues != 4 {
		t.Errorf("不合规字幕 %d 条，想要 4 条", board.Cues)
	}
	if board.Breaks != 6 {
		t.Errorf("共 %d 处，想要 6 处", board.Breaks)
	}
	if board.Worst != 5 || board.WorstCount != 3 {
		t.Errorf("最严重是第 %d 条 %d 处，想要第 5 条 3 处", board.Worst, board.WorstCount)
	}
	want := map[string]int{
		rules.IDRows: 1, rules.IDLong: 1, rules.IDOrder: 1,
		rules.IDWide: 1, rules.IDFast: 1, rules.IDPile: 1,
	}
	for id, n := range want {
		if board.Counts[id] != n {
			t.Errorf("%s 是 %d，想要 %d", id, board.Counts[id], n)
		}
	}
}

func TestTallyOnACleanSheet(t *testing.T) {
	one := sheet("s", clean)
	board := took(t, "统计干净的稿", func() check.Board { return check.Tally(one) })
	if board.Cues != 0 || board.Breaks != 0 || board.Worst != 0 || board.WorstCount != 0 {
		t.Errorf("干净的稿统计成 %+v", board)
	}
	if len(board.Lines()) != 0 || len(board.ByCount()) != 0 {
		t.Error("干净的稿不该有按规则的行")
	}
}

func TestBoardLinesFollowTheRuleOrder(t *testing.T) {
	one := sheet("s", rows, long, order, pile)
	lines := took(t, "按规则列出", func() []string { return check.Tally(one).Lines() })
	want := []string{"R-ORDER 1", "R-LONG 1", "R-WIDE 1", "R-ROWS 1", "R-FAST 1", "R-PILE 1"}
	if strings.Join(lines, " ") != strings.Join(want, " ") {
		t.Errorf("按规则是 %v，想要 %v", lines, want)
	}
}

func TestBoardByCountPutsTheCommonestFirst(t *testing.T) {
	one := sheet("s", rows, cue(9, 0, 3000, "甲", "乙", "丙"), long)
	lines := took(t, "按条数列出", func() []string { return check.Tally(one).ByCount() })
	want := []string{"R-ROWS 2", "R-LONG 1"}
	if strings.Join(lines, " ") != strings.Join(want, " ") {
		t.Errorf("按条数是 %v，想要 %v", lines, want)
	}
}

func TestRefuse(t *testing.T) {
	if err := took(t, "拦干净的稿", func() error { return check.Refuse(sheet("s", clean)) }); err != nil {
		t.Errorf("干净的稿不该被拦下：%v", err)
	}
	err := took(t, "拦有问题的稿", func() error { return check.Refuse(sheet("s", clean, rows, pile)) })
	if err == nil {
		t.Fatal("有问题的稿应当被拦下")
	}
	if errs.CodeOf(err) != errs.CodeRule {
		t.Errorf("失败码是 %s，想要 RULE", errs.CodeOf(err))
	}
	if errs.ExitOf(err) != 5 {
		t.Errorf("退出状态是 %d，想要 5", errs.ExitOf(err))
	}
	if !strings.Contains(err.Error(), "2 条字幕共 4 处") {
		t.Errorf("失败没有报出条数与处数：%v", err)
	}
}

func TestFaultsErrorText(t *testing.T) {
	one := took(t, "校对又宽又快的一条", func() check.Trouble { return check.Cue(pile) })
	text := one.Err.Error()
	if !strings.HasPrefix(text, "第 5 条字幕有 3 处问题：") {
		t.Errorf("印出来是 %q", text)
	}
	for _, want := range []string{"单行过宽", "语速过快", "宽度与语速同时超限"} {
		if !strings.Contains(text, want) {
			t.Errorf("印出来少了 %q：%s", want, text)
		}
	}
}

func TestNilFaults(t *testing.T) {
	var f *check.Faults
	if f.Count() != 0 {
		t.Error("空的合并失败应当是零处")
	}
	if f.Unwrap() != nil {
		t.Error("空的合并失败不该拆出东西")
	}
	if !strings.Contains(f.Error(), "没有问题") {
		t.Errorf("空的合并失败印成 %q", f.Error())
	}
	empty := &check.Faults{Index: 3}
	if empty.Count() != 0 || empty.Unwrap() != nil {
		t.Error("一处也没有的合并失败应当是零处")
	}
}

func TestLintPassesOnASoundSheet(t *testing.T) {
	one := sheet("s", clean, rows, long, order, pile)
	if err := took(t, "自检", func() error { return check.Lint(one) }); err != nil {
		t.Errorf("自检应当通过：%v", err)
	}
}

func TestFaultCarriesTheCode(t *testing.T) {
	one := took(t, "校对行数过多的一条", func() check.Trouble { return check.Cue(rows) })
	if !errors.Is(one.Err, errs.ErrRule) {
		t.Error("合并失败应当算 RULE")
	}
	var fault *errs.Fault
	if !errors.As(one.Err, &fault) {
		t.Fatal("合并失败里应当能取出一个 Fault")
	}
	if fault.Code != errs.CodeRule {
		t.Errorf("取出的 Fault 码是 %s，想要 RULE", fault.Code)
	}
}
