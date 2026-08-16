// Package report writes the boards the command line prints.
//
// Every board is a run of lines and nothing is written to a stream from here, so a
// board can be asserted line by line in a test. Nothing on a board is read off a
// clock: the offsets come from the sheet and the counts come from the rules, so a
// board is the same on every run and on every machine.
package report

import (
	"fmt"
	"strings"
	"time"

	"zimu/internal/check"
	"zimu/internal/errs"
	"zimu/internal/model"
	"zimu/internal/rules"
	"zimu/internal/split"
	"zimu/internal/tc"
	"zimu/internal/text"
	"zimu/internal/tidy"
	"zimu/internal/write"
)

// Sources lists the library.
func Sources(sheets []model.Sheet) []string {
	groups := model.AnchorGroups(sheets)
	out := make([]string, 0, len(sheets)+2)
	out = append(out, fmt.Sprintf("字幕稿 %d 份，基准时刻 %d 组",
		len(sheets), model.CountGroups(sheets)))
	for i, sheet := range sheets {
		out = append(out, fmt.Sprintf("%s %s %s %s 条 片长 %s 基准 %s 组 %d",
			text.Pad(sheet.ID, 8),
			text.Pad(sheet.Title, 26),
			text.Pad(sheet.Lang, 6),
			text.PadLeft(fmt.Sprintf("%d", sheet.Len()), 3),
			tc.Format(sheet.Runtime()),
			sheet.AnchorText(),
			groups[i]))
	}
	return out
}

// Overview is the headline board over the whole library.
func Overview(sheets []model.Sheet) []string {
	cues := 0
	dirty := 0
	breaks := 0
	counts := map[string]int{}
	worstSheet := ""
	worstCue := 0
	worstCount := 0
	for _, sheet := range sheets {
		cues += sheet.Len()
		board := check.Tally(sheet)
		dirty += board.Cues
		breaks += board.Breaks
		for id, n := range board.Counts {
			counts[id] += n
		}
		if board.WorstCount > worstCount {
			worstCount = board.WorstCount
			worstCue = board.Worst
			worstSheet = sheet.ID
		}
	}
	out := make([]string, 0, 8)
	out = append(out, "字幕时轴校对台账")
	out = append(out, fmt.Sprintf("字幕稿 %d 份 共 %d 条 基准时刻 %d 组",
		len(sheets), cues, model.CountGroups(sheets)))
	out = append(out, fmt.Sprintf("校对规则 %d 条", rules.Count()))
	out = append(out, fmt.Sprintf("不合规字幕 %d 条 共 %d 处", dirty, breaks))
	out = append(out, "按规则 "+byRule(counts))
	if worstCount > 0 {
		out = append(out, fmt.Sprintf("最严重 %s 第 %d 条 %d 处", worstSheet, worstCue, worstCount))
	} else {
		out = append(out, "最严重 无")
	}
	return out
}

// byRule writes a count per rule in the order the rule set holds the rules.
func byRule(counts map[string]int) string {
	parts := make([]string, 0, len(counts))
	for _, id := range rules.IDs() {
		if counts[id] == 0 {
			continue
		}
		parts = append(parts, fmt.Sprintf("%s %d", id, counts[id]))
	}
	if len(parts) == 0 {
		return "（无）"
	}
	return strings.Join(parts, " ")
}

// Rules lists the rule set.
func Rules() []string {
	set := rules.Set()
	out := make([]string, 0, len(set)+1)
	out = append(out, fmt.Sprintf("校对规则 %d 条", len(set)))
	for _, one := range set {
		parts := "—"
		if one.Compound() {
			parts = strings.Join(one.Parts, "+")
		}
		out = append(out, fmt.Sprintf("%s %s 限值 %s %s 组合 %s",
			text.Pad(one.ID, 9),
			text.Pad(one.Name, 20),
			text.PadLeft(fmt.Sprintf("%d", one.Limit), 5),
			text.Pad(one.Unit, 18),
			parts))
	}
	return out
}

// Cues lists a sheet cue by cue.
func Cues(sheet model.Sheet) []string {
	out := make([]string, 0, sheet.Len()+1)
	out = append(out, fmt.Sprintf("%s %s %d 条", sheet.ID, sheet.Title, sheet.Len()))
	for _, cue := range sheet.Cues {
		out = append(out, cueLine(cue))
	}
	return out
}

// cueLine writes one cue the way every board writes it.
func cueLine(cue model.Cue) string {
	who := cue.Speaker
	if who == "" {
		who = "—"
	}
	return fmt.Sprintf("%s %s 停留 %s 宽 %s 行 %d 语速 %s %s %s",
		text.PadLeft(fmt.Sprintf("%d", cue.Index), 3),
		tc.Span(cue.Start, cue.End),
		text.PadLeft(tc.Seconds(cue.Hold()), 7),
		text.PadLeft(fmt.Sprintf("%d", cue.Widest()), 3),
		cue.Rows(),
		text.PadLeft(fmt.Sprintf("%d", cue.Rate()), 4),
		text.Pad(who, 8),
		text.Head(cue.Text(), 40))
}

// Check writes the校对 board for one sheet.
func Check(sheet model.Sheet) []string {
	board := check.Tally(sheet)
	out := make([]string, 0, board.Breaks+3)
	out = append(out, fmt.Sprintf("%s 校对结果 %d 条 不合规 %d 条 共 %d 处",
		sheet.ID, sheet.Len(), board.Cues, board.Breaks))
	out = append(out, "按规则 "+byRule(board.Counts))
	for _, one := range check.Dirty(sheet) {
		for _, note := range one.Notes {
			out = append(out, "  第 "+fmt.Sprintf("%d", one.Index)+" 条 "+note.Line())
		}
	}
	if board.Cues == 0 {
		out = append(out, "  没有发现问题")
	}
	return out
}

// Faults writes the board that pairs what each cue was reported for against what
// can actually be matched on its folded failure.
func Faults(sheet model.Sheet) []string {
	dirty := check.Dirty(sheet)
	board := check.Tally(sheet)
	out := make([]string, 0, len(dirty)+3)
	out = append(out, fmt.Sprintf("%s 问题清单 %d 条", sheet.ID, len(dirty)))
	out = append(out, "按条数 "+strings.Join(board.ByCount(), " "))
	for _, one := range dirty {
		reported := strings.Join(one.RuleIDs(), "+")
		reachable := strings.Join(check.Reachable(one.Err), "+")
		mark := "一致"
		if reported != reachable {
			mark = "不一致"
		}
		out = append(out, fmt.Sprintf("第 %s 条 %d 处 报告 %s 可追 %s %s",
			text.PadLeft(fmt.Sprintf("%d", one.Index), 3),
			len(one.Notes),
			text.Pad(reported, 26),
			text.Pad(reachable, 26),
			mark))
	}
	if len(dirty) == 0 {
		out = append(out, "没有发现问题")
	}
	return out
}

// Lint checks every sheet in the library against itself.
func Lint(sheets []model.Sheet) ([]string, error) {
	out := make([]string, 0, len(sheets)+1)
	for _, sheet := range sheets {
		if err := check.Lint(sheet); err != nil {
			return nil, err
		}
		out = append(out, fmt.Sprintf("%s 自检通过 报告的规则都能从合并后的失败里追到", sheet.ID))
	}
	out = append(out, fmt.Sprintf("%d 份字幕稿全部自检通过", len(sheets)))
	return out, nil
}

// Stats writes the counting board for one sheet.
func Stats(sheet model.Sheet) []string {
	cells := 0
	runes := 0
	bytes := 0
	rows := 0
	for _, cue := range sheet.Cues {
		for _, line := range cue.Lines {
			cells += text.Cells(line)
			runes += text.Runes(line)
			bytes += text.Bytes(line)
		}
		rows += cue.Rows()
	}
	board := check.Tally(sheet)
	longest, hold := tidy.Longest(sheet)
	widestCue, widest := tidy.Widest(sheet)
	out := make([]string, 0, 12)
	out = append(out, fmt.Sprintf("%s %s 统计", sheet.ID, sheet.Title))
	out = append(out, fmt.Sprintf("条数 %d 行数 %d", sheet.Len(), rows))
	out = append(out, fmt.Sprintf("片长 %s 在屏总时长 %s", tc.Format(sheet.Runtime()), tc.Seconds(sheet.Hold())))
	out = append(out, fmt.Sprintf("宽度合计 %d 格 字符合计 %d 个 字节合计 %d", cells, runes, bytes))
	out = append(out, fmt.Sprintf("最久 第 %d 条 %s", longest.Index, tc.Seconds(hold)))
	out = append(out, fmt.Sprintf("最宽 第 %d 条 %d 格", widestCue.Index, widest))
	out = append(out, fmt.Sprintf("不合规 %d 条 共 %d 处", board.Cues, board.Breaks))
	out = append(out, "按规则 "+byRule(board.Counts))
	out = append(out, fmt.Sprintf("基准 %s", sheet.AnchorText()))
	return out
}

// Gaps writes the board of spaces between cues.
func Gaps(sheet model.Sheet) []string {
	all := tidy.Gaps(sheet)
	over := tidy.Overlaps(sheet)
	out := make([]string, 0, len(all)+2)
	out = append(out, fmt.Sprintf("%s 间隔 %d 处 其中重叠 %d 处", sheet.ID, len(all), len(over)))
	for _, g := range all {
		mark := ""
		if g.Overlap() {
			mark = " 重叠"
		}
		out = append(out, fmt.Sprintf("第 %s 条 → 第 %s 条 %s 秒%s",
			text.PadLeft(fmt.Sprintf("%d", g.Before), 3),
			text.PadLeft(fmt.Sprintf("%d", g.After), 3),
			text.PadLeft(tc.Seconds(g.Space), 8),
			mark))
	}
	return out
}

// Longest writes the board of the cues that stay on screen longest.
func Longest(sheet model.Sheet, top int) []string {
	ordered := sheet.Clone()
	holds := make([]model.Cue, len(ordered.Cues))
	copy(holds, ordered.Cues)
	// The order here is longest first, then by the number on the cue, so ties are
	// broken the same way on every run.
	for i := 0; i < len(holds); i++ {
		for j := i + 1; j < len(holds); j++ {
			swap := false
			if holds[j].Hold() > holds[i].Hold() {
				swap = true
			} else if holds[j].Hold() == holds[i].Hold() && holds[j].Index < holds[i].Index {
				swap = true
			}
			if swap {
				holds[i], holds[j] = holds[j], holds[i]
			}
		}
	}
	if top > len(holds) {
		top = len(holds)
	}
	out := make([]string, 0, top+1)
	out = append(out, fmt.Sprintf("%s 停留最久的 %d 条", sheet.ID, top))
	for i := 0; i < top; i++ {
		out = append(out, cueLine(holds[i]))
	}
	return out
}

// Tidy writes what tidying a sheet does to it.
func Tidy(sheet model.Sheet) []string {
	after := tidy.All(sheet)
	before := check.Tally(sheet)
	now := check.Tally(after)
	out := make([]string, 0, after.Len()+6)
	out = append(out, fmt.Sprintf("%s 整理 %d 条 → %d 条", sheet.ID, sheet.Len(), after.Len()))
	out = append(out, fmt.Sprintf("不合规 %d 条 %d 处 → %d 条 %d 处",
		before.Cues, before.Breaks, now.Cues, now.Breaks))
	out = append(out, fmt.Sprintf("重叠 %d 处 → %d 处", len(tidy.Overlaps(sheet)), len(tidy.Overlaps(after))))
	out = append(out, fmt.Sprintf("片长 %s → %s", tc.Format(sheet.Runtime()), tc.Format(after.Runtime())))
	for _, cue := range after.Cues {
		out = append(out, cueLine(cue))
	}
	return out
}

// Shift writes what moving a sheet does to it.
func Shift(sheet model.Sheet, byMS int) []string {
	after := tidy.Shift(sheet, time.Duration(byMS)*time.Millisecond)
	out := make([]string, 0, after.Len()+3)
	out = append(out, fmt.Sprintf("%s 平移 %d 毫秒", sheet.ID, byMS))
	out = append(out, fmt.Sprintf("片长 %s → %s", tc.Format(sheet.Runtime()), tc.Format(after.Runtime())))
	for _, cue := range after.Cues {
		out = append(out, cueLine(cue))
	}
	return out
}

// Join writes what merging two sheets does.
func Join(a, b model.Sheet) ([]string, error) {
	merged, err := tidy.Join(a, b)
	if err != nil {
		return nil, err
	}
	board := check.Tally(merged)
	out := make([]string, 0, merged.Len()+4)
	out = append(out, fmt.Sprintf("合并 %s + %s → %s", a.ID, b.ID, merged.ID))
	out = append(out, fmt.Sprintf("%d 条 + %d 条 → %d 条", a.Len(), b.Len(), merged.Len()))
	out = append(out, fmt.Sprintf("片长 %s 基准 %s", tc.Format(merged.Runtime()), merged.AnchorText()))
	out = append(out, fmt.Sprintf("不合规 %d 条 共 %d 处", board.Cues, board.Breaks))
	for _, cue := range merged.Cues {
		out = append(out, cueLine(cue))
	}
	return out, nil
}

// Pages writes what cutting a sheet into pages gives.
func Pages(sheet model.Sheet, size int) ([]string, error) {
	pages, err := split.Pages(sheet, size)
	if err != nil {
		return nil, err
	}
	seen, err := split.Cover(sheet, size)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(pages)*3+3)
	out = append(out, fmt.Sprintf("%s 分页 每页 %d 条 共 %d 页", sheet.ID, size, len(pages)))
	out = append(out, fmt.Sprintf("原有 %d 条 分页后覆盖 %d 条", sheet.Len(), seen))
	for _, page := range pages {
		out = append(out, page.Line())
		for _, cue := range page.Cues {
			out = append(out, "  "+cueLine(cue))
		}
	}
	return out, nil
}

// Export writes the sheet out page by page and reads every file back.
func Export(sheet model.Sheet, size int) ([]string, error) {
	parts, err := split.Sheets(sheet, size)
	if err != nil {
		return nil, err
	}
	dir, err := write.Dir("zimu-")
	if err != nil {
		return nil, err
	}
	defer write.Drop(dir)
	records, err := write.Check(dir, parts)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(records)+3)
	out = append(out, fmt.Sprintf("%s 导出 每页 %d 条 共 %d 个文件", sheet.ID, size, len(records)))
	for _, one := range records {
		out = append(out, "  "+one.Line())
	}
	out = append(out, "  "+write.Total(records).Line())
	out = append(out, "写出与回读一致")
	return out, nil
}

// Codes lists the exit statuses the tool leaves with.
func Codes() []string {
	out := make([]string, 0, len(errs.Codes())+1)
	out = append(out, "退出状态")
	for _, code := range errs.Codes() {
		out = append(out, fmt.Sprintf("%s %d", text.Pad(string(code), 10), errs.ExitOf(errs.Sentinel(code))))
	}
	return out
}
