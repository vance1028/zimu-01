package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

// Wait is how long a test in here is willing to wait for a subcommand.
const Wait = 3 * time.Second

// stuck remembers that a subcommand has already failed to come back once, so the
// rest of the package fails straight away instead of waiting all over again.
var stuck bool

// result is what one subcommand left behind.
type result struct {
	code int
	out  string
	err  string
}

// Lines is the standard output, one entry per line, with the trailing blank dropped.
func (r result) Lines() []string {
	trimmed := strings.TrimSuffix(r.out, "\n")
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, "\n")
}

// run runs one subcommand on another goroutine and hands back what it left behind.
//
// Every board reaches for the rule set, which is built once behind a guard, so a
// build that cannot finish holds every subcommand for ever. A test that waits for
// ever reports nothing, so every subcommand goes through here.
func run(t *testing.T, args ...string) result {
	t.Helper()
	if stuck {
		t.Fatalf("此前已经卡住过，%s 不再等待", strings.Join(args, " "))
		return result{}
	}
	done := make(chan result, 1)
	go func() {
		var out, errOut bytes.Buffer
		code := Run(args, &out, &errOut)
		done <- result{code: code, out: out.String(), err: errOut.String()}
	}()
	select {
	case got := <-done:
		return got
	case <-time.After(Wait):
		stuck = true
		t.Fatalf("zimu %s 等了 %v 还没回来：卡住了，不是慢", strings.Join(args, " "), Wait)
		return result{}
	}
}

func TestVersion(t *testing.T) {
	got := run(t, "version")
	if got.code != 0 {
		t.Fatalf("退出状态是 %d：%s", got.code, got.err)
	}
	if strings.TrimSpace(got.out) != Version {
		t.Errorf("印出 %q，想要 %q", got.out, Version)
	}
}

func TestHelpListsEverySubcommand(t *testing.T) {
	got := run(t, "help")
	if got.code != 0 {
		t.Fatalf("退出状态是 %d：%s", got.code, got.err)
	}
	for _, name := range names() {
		if !strings.Contains(got.out, name) {
			t.Errorf("说明里没有 %q", name)
		}
	}
	if len(got.Lines()) != len(usage) {
		t.Errorf("印出 %d 行，说明有 %d 行", len(got.Lines()), len(usage))
	}
}

func TestNoSubcommand(t *testing.T) {
	got := run(t)
	if got.code != 2 {
		t.Errorf("退出状态是 %d，想要 2", got.code)
	}
	if !strings.Contains(got.err, "没有给出子命令") {
		t.Errorf("说的是 %q", got.err)
	}
	if got.out != "" {
		t.Errorf("失败时不该往标准输出写东西：%q", got.out)
	}
}

func TestUnknownSubcommand(t *testing.T) {
	got := run(t, "nonsense")
	if got.code != 2 {
		t.Errorf("退出状态是 %d，想要 2", got.code)
	}
	if !strings.Contains(got.err, "不认识的子命令") {
		t.Errorf("说的是 %q", got.err)
	}
}

func TestBareSubcommandsRefuseOptions(t *testing.T) {
	for _, name := range []string{"version", "help", "codes", "sources", "overview", "lint"} {
		got := run(t, name, "-sheet", "zh")
		if got.code != 2 {
			t.Errorf("%s 带选项时退出状态是 %d，想要 2", name, got.code)
		}
		if !strings.Contains(got.err, "不接受选项") {
			t.Errorf("%s 带选项时说的是 %q", name, got.err)
		}
	}
}

func TestCodes(t *testing.T) {
	got := run(t, "codes")
	if got.code != 0 {
		t.Fatalf("退出状态是 %d：%s", got.code, got.err)
	}
	for _, piece := range []string{"USAGE      2", "NOT_FOUND  3", "PARSE      4", "RULE       5", "IO         6", "MISMATCH   7", "INTERNAL   1"} {
		if !strings.Contains(got.out, piece) {
			t.Errorf("状态板少了 %q", piece)
		}
	}
}

func TestSources(t *testing.T) {
	got := run(t, "sources")
	if got.code != 0 {
		t.Fatalf("退出状态是 %d：%s", got.code, got.err)
	}
	lines := got.Lines()
	if len(lines) != 4 {
		t.Fatalf("印出 %d 行：%v", len(lines), lines)
	}
	if lines[0] != "字幕稿 3 份，基准时刻 2 组" {
		t.Errorf("第一行是 %q", lines[0])
	}
}

func TestOverview(t *testing.T) {
	got := run(t, "overview")
	if got.code != 0 {
		t.Fatalf("退出状态是 %d：%s", got.code, got.err)
	}
	for _, piece := range []string{
		"字幕稿 3 份 共 24 条 基准时刻 2 组",
		"校对规则 7 条",
		"不合规字幕 10 条 共 12 处",
		"最严重 zh 第 9 条 3 处",
	} {
		if !strings.Contains(got.out, piece) {
			t.Errorf("概览少了 %q", piece)
		}
	}
}

func TestRules(t *testing.T) {
	got := run(t, "rules")
	if got.code != 0 {
		t.Fatalf("退出状态是 %d：%s", got.code, got.err)
	}
	if len(got.Lines()) != 8 {
		t.Errorf("印出 %d 行", len(got.Lines()))
	}
	one := run(t, "rules", "-id", "R-PILE")
	if one.code != 0 {
		t.Fatalf("退出状态是 %d：%s", one.code, one.err)
	}
	if !strings.Contains(one.out, "组合 R-WIDE+R-FAST") {
		t.Errorf("印出 %q", one.out)
	}
	bad := run(t, "rules", "-id", "R-NOPE")
	if bad.code != 3 {
		t.Errorf("不存在的规则退出状态是 %d，想要 3", bad.code)
	}
}

func TestSheetBoards(t *testing.T) {
	for _, name := range []string{"cues", "check", "faults", "stats", "gaps", "tidy"} {
		got := run(t, name, "-sheet", "zh")
		if got.code != 0 {
			t.Errorf("%s 的退出状态是 %d：%s", name, got.code, got.err)
			continue
		}
		if len(got.Lines()) < 2 {
			t.Errorf("%s 只印出 %d 行", name, len(got.Lines()))
		}
		// 不给 -sheet 时应当落到播出版，与显式给出的结果相同。
		bare := run(t, name)
		if bare.out != got.out {
			t.Errorf("%s 不给 -sheet 时的结果与给 zh 不同", name)
		}
		missing := run(t, name, "-sheet", "nope")
		if missing.code != 3 {
			t.Errorf("%s 指向不存在的稿时退出状态是 %d，想要 3", name, missing.code)
		}
		extra := run(t, name, "-sheet", "zh", "多余")
		if extra.code != 2 {
			t.Errorf("%s 带多余参数时退出状态是 %d，想要 2", name, extra.code)
		}
		unknown := run(t, name, "-nope", "1")
		if unknown.code != 2 {
			t.Errorf("%s 带不认识的选项时退出状态是 %d，想要 2", name, unknown.code)
		}
	}
}

func TestCheckStrict(t *testing.T) {
	got := run(t, "check", "-sheet", "zh", "-strict")
	if got.code != 5 {
		t.Errorf("有问题的稿严格校对时退出状态是 %d，想要 5", got.code)
	}
	if !strings.Contains(got.err, "7 条字幕共 9 处不合规") {
		t.Errorf("说的是 %q", got.err)
	}
	if got.out != "" {
		t.Errorf("严格校对失败时不该往标准输出写东西：%q", got.out)
	}
}

func TestFaultsPairsReportedAgainstReachable(t *testing.T) {
	got := run(t, "faults", "-sheet", "zh")
	if got.code != 0 {
		t.Fatalf("退出状态是 %d：%s", got.code, got.err)
	}
	if !strings.Contains(got.out, "报告 R-WIDE+R-FAST+R-PILE") {
		t.Errorf("问题清单少了第 9 条的三处：%s", got.out)
	}
	if !strings.Contains(got.out, "可追 R-WIDE+R-FAST+R-PILE") {
		t.Errorf("第 9 条的三处都应当能追到：%s", got.out)
	}
	if strings.Contains(got.out, "不一致") {
		t.Errorf("问题清单里出现了不一致：%s", got.out)
	}
}

func TestLint(t *testing.T) {
	got := run(t, "lint")
	if got.code != 0 {
		t.Fatalf("自检的退出状态是 %d：%s", got.code, got.err)
	}
	if !strings.Contains(got.out, "3 份字幕稿全部自检通过") {
		t.Errorf("自检印出 %q", got.out)
	}
}

func TestLongest(t *testing.T) {
	got := run(t, "longest", "-sheet", "zh", "-top", "4")
	if got.code != 0 {
		t.Fatalf("退出状态是 %d：%s", got.code, got.err)
	}
	if len(got.Lines()) != 5 {
		t.Errorf("印出 %d 行", len(got.Lines()))
	}
	for _, top := range []string{"0", "-1"} {
		bad := run(t, "longest", "-top", top)
		if bad.code != 2 {
			t.Errorf("-top %s 的退出状态是 %d，想要 2", top, bad.code)
		}
	}
}

func TestShift(t *testing.T) {
	got := run(t, "shift", "-sheet", "zh", "-by", "1500")
	if got.code != 0 {
		t.Fatalf("退出状态是 %d：%s", got.code, got.err)
	}
	if !strings.Contains(got.out, "片长 00:00:46,000 → 00:00:47,500") {
		t.Errorf("印出 %q", got.out)
	}
	zero := run(t, "shift", "-by", "0")
	if zero.code != 2 {
		t.Errorf("-by 0 的退出状态是 %d，想要 2", zero.code)
	}
	back := run(t, "shift", "-by", "-1000")
	if back.code != 0 {
		t.Errorf("往前平移的退出状态是 %d：%s", back.code, back.err)
	}
}

func TestMerge(t *testing.T) {
	got := run(t, "merge", "-a", "zh", "-b", "revise")
	if got.code != 0 {
		t.Fatalf("退出状态是 %d：%s", got.code, got.err)
	}
	if !strings.Contains(got.out, "13 条 + 5 条 → 18 条") {
		t.Errorf("印出 %q", got.out)
	}
	// 不给选项时应当落到播出版加补录版。
	bare := run(t, "merge")
	if bare.out != got.out {
		t.Error("不给选项时的结果与给 zh/revise 不同")
	}
	bad := run(t, "merge", "-a", "zh", "-b", "en")
	if bad.code != 5 {
		t.Errorf("基准时刻不同时退出状态是 %d，想要 5", bad.code)
	}
	if !strings.Contains(bad.err, "基准时刻不同") {
		t.Errorf("说的是 %q", bad.err)
	}
	same := run(t, "merge", "-a", "zh", "-b", "zh")
	if same.code != 2 {
		t.Errorf("自己和自己合并时退出状态是 %d，想要 2", same.code)
	}
	missing := run(t, "merge", "-a", "nope", "-b", "zh")
	if missing.code != 3 {
		t.Errorf("指向不存在的稿时退出状态是 %d，想要 3", missing.code)
	}
}

func TestPages(t *testing.T) {
	got := run(t, "pages", "-sheet", "zh", "-size", "5")
	if got.code != 0 {
		t.Fatalf("退出状态是 %d：%s", got.code, got.err)
	}
	if !strings.Contains(got.out, "原有 13 条 分页后覆盖 13 条") {
		t.Errorf("印出 %q", got.out)
	}
	if !strings.Contains(got.out, "第 2 页 5 条 首条 6 末条 10") {
		t.Errorf("第 2 页那一行不对：%s", got.out)
	}
	bad := run(t, "pages", "-size", "0")
	if bad.code != 2 {
		t.Errorf("每页 0 条的退出状态是 %d，想要 2", bad.code)
	}
}

func TestExport(t *testing.T) {
	got := run(t, "export", "-sheet", "zh", "-size", "5")
	if got.code != 0 {
		t.Fatalf("退出状态是 %d：%s", got.code, got.err)
	}
	if !strings.Contains(got.out, "zh 导出 每页 5 条 共 3 个文件") {
		t.Errorf("印出 %q", got.out)
	}
	if !strings.Contains(got.out, "写出与回读一致") {
		t.Errorf("导出没有报出回读一致：%s", got.out)
	}
	if strings.Contains(got.out, " 0 字节") {
		t.Errorf("导出的文件是空的：%s", got.out)
	}
	small := run(t, "export", "-sheet", "revise", "-size", "2")
	if small.code != 0 {
		t.Errorf("补录版导出的退出状态是 %d：%s", small.code, small.err)
	}
	bad := run(t, "export", "-size", "0")
	if bad.code != 2 {
		t.Errorf("每页 0 条的退出状态是 %d，想要 2", bad.code)
	}
}

func TestEverySubcommandInTheHelpBoardWorks(t *testing.T) {
	// 每个子命令都要能跑起来，说明板上不能有名字对不上的东西。
	args := map[string][]string{
		"version":  {"version"},
		"help":     {"help"},
		"codes":    {"codes"},
		"sources":  {"sources"},
		"overview": {"overview"},
		"rules":    {"rules"},
		"cues":     {"cues", "-sheet", "en"},
		"check":    {"check", "-sheet", "en"},
		"faults":   {"faults", "-sheet", "en"},
		"lint":     {"lint"},
		"stats":    {"stats", "-sheet", "en"},
		"gaps":     {"gaps", "-sheet", "en"},
		"longest":  {"longest", "-sheet", "en"},
		"tidy":     {"tidy", "-sheet", "en"},
		"shift":    {"shift", "-sheet", "en", "-by", "500"},
		"merge":    {"merge", "-a", "zh", "-b", "revise"},
		"pages":    {"pages", "-sheet", "en", "-size", "2"},
		"export":   {"export", "-sheet", "en", "-size", "2"},
	}
	for _, name := range names() {
		argv, ok := args[name]
		if !ok {
			t.Errorf("说明板上的 %q 没有试到", name)
			continue
		}
		got := run(t, argv...)
		if got.code != 0 {
			t.Errorf("%s 的退出状态是 %d：%s", name, got.code, got.err)
		}
		if len(got.Lines()) == 0 {
			t.Errorf("%s 什么也没印出来", name)
		}
	}
}
