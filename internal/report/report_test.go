package report_test

import (
	"strings"
	"testing"

	"zimu/internal/model"
	"zimu/internal/report"
	"zimu/internal/seed"
)

// library is the built-in library, or the test dies trying.
func library(t *testing.T) []model.Sheet {
	t.Helper()
	all, err := seed.Library()
	if err != nil {
		t.Fatalf("内置字幕稿建不起来：%v", err)
	}
	return all
}

// find is one built-in sheet, or the test dies trying.
func find(t *testing.T, id string) model.Sheet {
	t.Helper()
	one, err := seed.Find(id)
	if err != nil {
		t.Fatalf("找不到 %s：%v", id, err)
	}
	return one
}

// has reports whether any line on a board holds the piece.
func has(lines []string, piece string) bool {
	for _, line := range lines {
		if strings.Contains(line, piece) {
			return true
		}
	}
	return false
}

func TestSources(t *testing.T) {
	all := library(t)
	lines := board(t, "来源板", func() []string { return report.Sources(all) })
	if len(lines) != 4 {
		t.Fatalf("来源板有 %d 行：%v", len(lines), lines)
	}
	if lines[0] != "字幕稿 3 份，基准时刻 2 组" {
		t.Errorf("第一行是 %q", lines[0])
	}
	for i, id := range []string{"zh", "en", "revise"} {
		if !strings.HasPrefix(lines[i+1], id) {
			t.Errorf("第 %d 行不是 %s：%q", i+1, id, lines[i+1])
		}
	}
	if !strings.HasSuffix(lines[1], "组 1") || !strings.HasSuffix(lines[3], "组 1") {
		t.Errorf("播出版与补录版应当同组：\n%q\n%q", lines[1], lines[3])
	}
	if !strings.HasSuffix(lines[2], "组 2") {
		t.Errorf("英文轨应当自己一组：%q", lines[2])
	}
}

func TestOverview(t *testing.T) {
	all := library(t)
	lines := board(t, "概览板", func() []string { return report.Overview(all) })
	want := []string{
		"字幕时轴校对台账",
		"字幕稿 3 份 共 24 条 基准时刻 2 组",
		"校对规则 7 条",
		"不合规字幕 10 条 共 12 处",
		"按规则 R-ORDER 1 R-SHORT 2 R-LONG 1 R-WIDE 4 R-ROWS 1 R-FAST 2 R-PILE 1",
		"最严重 zh 第 9 条 3 处",
	}
	if len(lines) != len(want) {
		t.Fatalf("概览板有 %d 行：%v", len(lines), lines)
	}
	for i := range want {
		if lines[i] != want[i] {
			t.Errorf("第 %d 行是 %q，想要 %q", i, lines[i], want[i])
		}
	}
}

func TestOverviewOnACleanLibrary(t *testing.T) {
	one := find(t, seed.IDBroadcast)
	one.Cues = one.Cues[:2]
	lines := board(t, "概览板", func() []string { return report.Overview([]model.Sheet{one}) })
	if !has(lines, "不合规字幕 0 条 共 0 处") {
		t.Errorf("干净的库应当报出 0 条 0 处：%v", lines)
	}
	if !has(lines, "最严重 无") {
		t.Errorf("干净的库应当报出最严重无：%v", lines)
	}
	if !has(lines, "按规则 （无）") {
		t.Errorf("干净的库按规则应当是（无）：%v", lines)
	}
}

func TestRules(t *testing.T) {
	lines := board(t, "规则板", func() []string { return report.Rules() })
	if len(lines) != 8 {
		t.Fatalf("规则板有 %d 行：%v", len(lines), lines)
	}
	if lines[0] != "校对规则 7 条" {
		t.Errorf("第一行是 %q", lines[0])
	}
	for i, id := range []string{"R-ORDER", "R-SHORT", "R-LONG", "R-WIDE", "R-ROWS", "R-FAST", "R-PILE"} {
		if !strings.HasPrefix(lines[i+1], id) {
			t.Errorf("第 %d 行不是 %s：%q", i+1, id, lines[i+1])
		}
	}
	if !strings.HasSuffix(lines[7], "组合 R-WIDE+R-FAST") {
		t.Errorf("组合规则那一行是 %q", lines[7])
	}
	for i := 1; i <= 6; i++ {
		if !strings.HasSuffix(lines[i], "组合 —") {
			t.Errorf("第 %d 行不该有组合：%q", i, lines[i])
		}
	}
}

func TestCues(t *testing.T) {
	one := find(t, seed.IDBroadcast)
	lines := board(t, "逐条板", func() []string { return report.Cues(one) })
	if len(lines) != one.Len()+1 {
		t.Fatalf("逐条板有 %d 行，想要 %d 行", len(lines), one.Len()+1)
	}
	if lines[0] != "zh 祁连山纪事 播出版 13 条" {
		t.Errorf("第一行是 %q", lines[0])
	}
	if !strings.Contains(lines[1], "00:00:01,000 --> 00:00:03,400") {
		t.Errorf("第 1 条那一行是 %q", lines[1])
	}
	if !strings.Contains(lines[1], "停留   2.400") {
		t.Errorf("第 1 条那一行没有停留：%q", lines[1])
	}
	if !strings.Contains(lines[8], "行 3") {
		t.Errorf("第 8 条应当是三行：%q", lines[8])
	}
	if !strings.Contains(lines[8], "—") {
		t.Errorf("第 8 条没有说话人时应当写一个破折号：%q", lines[8])
	}
}

func TestCheck(t *testing.T) {
	one := find(t, seed.IDBroadcast)
	lines := board(t, "校对板", func() []string { return report.Check(one) })
	if lines[0] != "zh 校对结果 13 条 不合规 7 条 共 9 处" {
		t.Errorf("第一行是 %q", lines[0])
	}
	if lines[1] != "按规则 R-ORDER 1 R-SHORT 1 R-LONG 1 R-WIDE 2 R-ROWS 1 R-FAST 2 R-PILE 1" {
		t.Errorf("第二行是 %q", lines[1])
	}
	if len(lines) != 2+9 {
		t.Fatalf("校对板有 %d 行：%v", len(lines), lines)
	}
	if !has(lines, "第 9 条 R-PILE 宽度与语速同时超限 实测 2 条 限值 2") {
		t.Errorf("校对板少了第 9 条的组合规则：%v", lines)
	}
}

func TestCheckOnACleanSheet(t *testing.T) {
	one := find(t, seed.IDBroadcast)
	one.Cues = one.Cues[:2]
	lines := board(t, "校对板", func() []string { return report.Check(one) })
	if !has(lines, "没有发现问题") {
		t.Errorf("干净的稿应当报出没有发现问题：%v", lines)
	}
}

func TestFaultsPairsReportedAgainstReachable(t *testing.T) {
	one := find(t, seed.IDBroadcast)
	lines := board(t, "问题清单", func() []string { return report.Faults(one) })
	if lines[0] != "zh 问题清单 7 条" {
		t.Errorf("第一行是 %q", lines[0])
	}
	if lines[1] != "按条数 R-FAST 2 R-WIDE 2 R-LONG 1 R-ORDER 1 R-PILE 1 R-ROWS 1 R-SHORT 1" {
		t.Errorf("第二行是 %q", lines[1])
	}
	if len(lines) != 2+7 {
		t.Fatalf("问题清单有 %d 行：%v", len(lines), lines)
	}
	for _, line := range lines[2:] {
		if !strings.HasSuffix(line, "一致") || strings.HasSuffix(line, "不一致") {
			t.Errorf("这一行的报告与可追不一致：%q", line)
		}
	}
	if !has(lines, "报告 R-WIDE+R-FAST+R-PILE") {
		t.Errorf("问题清单少了第 9 条的三处：%v", lines)
	}
	if !has(lines, "可追 R-WIDE+R-FAST+R-PILE") {
		t.Errorf("第 9 条的三处都应当能追到：%v", lines)
	}
}

func TestFaultsOnACleanSheet(t *testing.T) {
	one := find(t, seed.IDBroadcast)
	one.Cues = one.Cues[:2]
	lines := board(t, "问题清单", func() []string { return report.Faults(one) })
	if !has(lines, "没有发现问题") {
		t.Errorf("干净的稿应当报出没有发现问题：%v", lines)
	}
}

func TestLint(t *testing.T) {
	all := library(t)
	type answer struct {
		lines []string
		err   error
	}
	got := board(t, "自检", func() answer {
		lines, err := report.Lint(all)
		return answer{lines, err}
	})
	if got.err != nil {
		t.Fatalf("自检没有通过：%v", got.err)
	}
	if len(got.lines) != 4 {
		t.Fatalf("自检板有 %d 行：%v", len(got.lines), got.lines)
	}
	if got.lines[3] != "3 份字幕稿全部自检通过" {
		t.Errorf("最后一行是 %q", got.lines[3])
	}
}

func TestStats(t *testing.T) {
	one := find(t, seed.IDBroadcast)
	lines := board(t, "统计板", func() []string { return report.Stats(one) })
	want := []string{
		"zh 祁连山纪事 播出版 统计",
		"条数 13 行数 16",
		"片长 00:00:46,000 在屏总时长 35.600",
		"宽度合计 228 格 字符合计 114 个 字节合计 342",
		"最久 第 4 条 9.000",
		"最宽 第 6 条 26 格",
		"不合规 7 条 共 9 处",
		"按规则 R-ORDER 1 R-SHORT 1 R-LONG 1 R-WIDE 2 R-ROWS 1 R-FAST 2 R-PILE 1",
		"基准 2026-08-16 20:00:00 +08:00",
	}
	if len(lines) != len(want) {
		t.Fatalf("统计板有 %d 行：%v", len(lines), lines)
	}
	for i := range want {
		if lines[i] != want[i] {
			t.Errorf("第 %d 行是 %q，想要 %q", i, lines[i], want[i])
		}
	}
}

func TestStatsOnTheEnglishTrackWhereCellsAndCharactersAgree(t *testing.T) {
	one := find(t, seed.IDEnglish)
	lines := board(t, "统计板", func() []string { return report.Stats(one) })
	if !has(lines, "宽度合计 91 格 字符合计 91 个 字节合计 91") {
		t.Errorf("英文轨三个计数应当相同：%v", lines)
	}
}

func TestGaps(t *testing.T) {
	one := find(t, seed.IDBroadcast)
	lines := board(t, "间隔板", func() []string { return report.Gaps(one) })
	if lines[0] != "zh 间隔 12 处 其中重叠 1 处" {
		t.Errorf("第一行是 %q", lines[0])
	}
	if len(lines) != 13 {
		t.Fatalf("间隔板有 %d 行：%v", len(lines), lines)
	}
	marked := 0
	for _, line := range lines[1:] {
		if strings.HasSuffix(line, "重叠") {
			marked++
		}
	}
	if marked != 1 {
		t.Errorf("标出 %d 处重叠，想要 1 处", marked)
	}
}

func TestLongest(t *testing.T) {
	one := find(t, seed.IDBroadcast)
	lines := board(t, "最久板", func() []string { return report.Longest(one, 4) })
	if lines[0] != "zh 停留最久的 4 条" {
		t.Errorf("第一行是 %q", lines[0])
	}
	if len(lines) != 5 {
		t.Fatalf("最久板有 %d 行：%v", len(lines), lines)
	}
	if !strings.Contains(lines[1], "停留   9.000") {
		t.Errorf("第一名是 %q", lines[1])
	}
	// 第 8 条与第 10 条都停留三秒，序号小的在前。
	if !strings.HasPrefix(strings.TrimSpace(lines[3]), "8") {
		t.Errorf("第三名是 %q，同长时应当序号小的在前", lines[3])
	}
	if !strings.HasPrefix(strings.TrimSpace(lines[4]), "10") {
		t.Errorf("第四名是 %q", lines[4])
	}
	over := board(t, "最久板要多了", func() []string { return report.Longest(one, 99) })
	if len(over) != one.Len()+1 {
		t.Errorf("要 99 条只有 13 条时给了 %d 行", len(over))
	}
}

func TestTidy(t *testing.T) {
	one := find(t, seed.IDBroadcast)
	lines := board(t, "整理板", func() []string { return report.Tidy(one) })
	want := []string{
		"zh 整理 13 条 → 10 条",
		"不合规 7 条 9 处 → 3 条 4 处",
		"重叠 1 处 → 0 处",
		"片长 00:00:46,000 → 00:00:46,000",
	}
	for i := range want {
		if lines[i] != want[i] {
			t.Errorf("第 %d 行是 %q，想要 %q", i, lines[i], want[i])
		}
	}
	if len(lines) != len(want)+10 {
		t.Fatalf("整理板有 %d 行：%v", len(lines), lines)
	}
}

func TestShift(t *testing.T) {
	one := find(t, seed.IDBroadcast)
	lines := board(t, "平移板", func() []string { return report.Shift(one, 1500) })
	if lines[0] != "zh 平移 1500 毫秒" {
		t.Errorf("第一行是 %q", lines[0])
	}
	if lines[1] != "片长 00:00:46,000 → 00:00:47,500" {
		t.Errorf("第二行是 %q", lines[1])
	}
	back := board(t, "往前平移", func() []string { return report.Shift(one, -1000) })
	if back[1] != "片长 00:00:46,000 → 00:00:45,000" {
		t.Errorf("往前平移后是 %q", back[1])
	}
}

func TestJoin(t *testing.T) {
	zh := find(t, seed.IDBroadcast)
	revise := find(t, seed.IDRevise)
	en := find(t, seed.IDEnglish)

	type answer struct {
		lines []string
		err   error
	}
	got := board(t, "合并板", func() answer {
		lines, err := report.Join(zh, revise)
		return answer{lines, err}
	})
	if got.err != nil {
		t.Fatalf("同一时刻的两份稿应当能合并：%v", got.err)
	}
	want := []string{
		"合并 zh + revise → zh+revise",
		"13 条 + 5 条 → 18 条",
		"片长 00:01:01,000 基准 2026-08-16 20:00:00 +08:00",
		"不合规 8 条 共 10 处",
	}
	for i := range want {
		if got.lines[i] != want[i] {
			t.Errorf("第 %d 行是 %q，想要 %q", i, got.lines[i], want[i])
		}
	}
	if len(got.lines) != len(want)+18 {
		t.Fatalf("合并板有 %d 行", len(got.lines))
	}

	bad := board(t, "合并不同节目", func() answer {
		lines, err := report.Join(zh, en)
		return answer{lines, err}
	})
	if bad.err == nil {
		t.Fatal("基准时刻不同的两份稿不该合并")
	}
	if !strings.Contains(bad.err.Error(), "基准时刻不同") {
		t.Errorf("拒绝的话是 %q", bad.err.Error())
	}
}

func TestPages(t *testing.T) {
	one := find(t, seed.IDBroadcast)
	type answer struct {
		lines []string
		err   error
	}
	got := board(t, "分页板", func() answer {
		lines, err := report.Pages(one, 5)
		return answer{lines, err}
	})
	if got.err != nil {
		t.Fatalf("分不了页：%v", got.err)
	}
	if got.lines[0] != "zh 分页 每页 5 条 共 3 页" {
		t.Errorf("第一行是 %q", got.lines[0])
	}
	if got.lines[1] != "原有 13 条 分页后覆盖 13 条" {
		t.Errorf("第二行是 %q", got.lines[1])
	}
	if !has(got.lines, "第 2 页 5 条 首条 6 末条 10") {
		t.Errorf("第 2 页那一行不对：%v", got.lines)
	}
	if !has(got.lines, "（转第 2 页）") {
		t.Errorf("少了续页标记：%v", got.lines)
	}

	bad := board(t, "分页要 0 条", func() answer {
		lines, err := report.Pages(one, 0)
		return answer{lines, err}
	})
	if bad.err == nil {
		t.Error("每页 0 条应当被拒绝")
	}
}

func TestExport(t *testing.T) {
	one := find(t, seed.IDBroadcast)
	type answer struct {
		lines []string
		err   error
	}
	got := board(t, "导出板", func() answer {
		lines, err := report.Export(one, 5)
		return answer{lines, err}
	})
	if got.err != nil {
		t.Fatalf("导不出来：%v", got.err)
	}
	if got.lines[0] != "zh 导出 每页 5 条 共 3 个文件" {
		t.Errorf("第一行是 %q", got.lines[0])
	}
	if len(got.lines) != 1+3+1+1 {
		t.Fatalf("导出板有 %d 行：%v", len(got.lines), got.lines)
	}
	if got.lines[len(got.lines)-1] != "写出与回读一致" {
		t.Errorf("最后一行是 %q", got.lines[len(got.lines)-1])
	}
	for _, line := range got.lines[1:4] {
		if strings.Contains(line, " 0 字节") {
			t.Errorf("导出的文件是空的：%q", line)
		}
	}
	if !has(got.lines, "合计") {
		t.Errorf("少了合计那一行：%v", got.lines)
	}
}

func TestCodes(t *testing.T) {
	lines := board(t, "状态板", func() []string { return report.Codes() })
	if lines[0] != "退出状态" {
		t.Errorf("第一行是 %q", lines[0])
	}
	if len(lines) != 8 {
		t.Fatalf("状态板有 %d 行：%v", len(lines), lines)
	}
	if !has(lines, "MISMATCH   7") {
		t.Errorf("少了 MISMATCH：%v", lines)
	}
}
