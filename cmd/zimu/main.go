// Command zimu is a subtitle cue sheet checker and tidier.
//
// It works on the cue sheets it ships with, so it needs no files and no network to
// be useful. Every subcommand writes a board to the standard output and leaves with
// 0; a subcommand that cannot do what it was asked writes the failure to the
// standard error and leaves with the status that failure's code stands for.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"zimu/internal/check"
	"zimu/internal/errs"
	"zimu/internal/model"
	"zimu/internal/report"
	"zimu/internal/rules"
	"zimu/internal/seed"
)

// Version is what the tool answers when asked.
const Version = "zimu 1.0.0"

// usage is the help board.
var usage = []string{
	"zimu — 字幕时轴校对与整理工具",
	"",
	"用法：zimu <子命令> [选项]",
	"",
	"子命令：",
	"  version                        打印版本",
	"  help                           打印本说明",
	"  codes                          列出退出状态",
	"  sources                        列出内置字幕稿",
	"  overview                       全库概览",
	"  rules [-id R-WIDE]             列出校对规则",
	"  cues -sheet zh                 逐条列出字幕",
	"  check -sheet zh [-strict]      校对一份字幕稿",
	"  faults -sheet zh               问题清单，并核对可追溯性",
	"  lint                           自检：报告的规则是否都能追到",
	"  stats -sheet zh                统计一份字幕稿",
	"  gaps -sheet zh                 列出条间间隔与重叠",
	"  longest -sheet zh [-top 3]     停留最久的若干条",
	"  tidy -sheet zh                 整理时轴与分行",
	"  shift -sheet zh -by 1500       整体平移毫秒数",
	"  merge -a zh -b revise          合并两份基准时刻相同的字幕稿",
	"  pages -sheet zh [-size 5]      分页",
	"  export -sheet zh [-size 5]     导出分页文件并回读校验",
	"",
	"退出状态：0 正常 1 内部错误 2 用法错误 3 找不到对象 4 解析失败 5 规则不满足 6 读写失败 7 自相矛盾",
}

func main() {
	os.Exit(Run(os.Args[1:], os.Stdout, os.Stderr))
}

// Run does what the command line asks and hands back the status to leave with.
func Run(args []string, out, errOut io.Writer) int {
	lines, err := dispatch(args)
	if err != nil {
		fmt.Fprintln(errOut, err.Error())
		return errs.ExitOf(err)
	}
	for _, line := range lines {
		fmt.Fprintln(out, line)
	}
	return 0
}

// dispatch works out which board was asked for.
func dispatch(args []string) ([]string, error) {
	if len(args) == 0 {
		return nil, errs.New(errs.CodeUsage, "没有给出子命令，可用的是 %s", strings.Join(names(), " "))
	}
	name, rest := args[0], args[1:]
	switch name {
	case "version":
		return []string{Version}, bare(name, rest)
	case "help":
		return usage, bare(name, rest)
	case "codes":
		return report.Codes(), bare(name, rest)
	case "sources":
		if err := bare(name, rest); err != nil {
			return nil, err
		}
		all, err := seed.Library()
		if err != nil {
			return nil, err
		}
		return report.Sources(all), nil
	case "overview":
		if err := bare(name, rest); err != nil {
			return nil, err
		}
		all, err := seed.Library()
		if err != nil {
			return nil, err
		}
		return report.Overview(all), nil
	case "lint":
		if err := bare(name, rest); err != nil {
			return nil, err
		}
		all, err := seed.Library()
		if err != nil {
			return nil, err
		}
		return report.Lint(all)
	case "rules":
		return doRules(rest)
	case "cues":
		return oneSheet(name, rest, report.Cues)
	case "check":
		return doCheck(rest)
	case "faults":
		return oneSheet(name, rest, report.Faults)
	case "stats":
		return oneSheet(name, rest, report.Stats)
	case "gaps":
		return oneSheet(name, rest, report.Gaps)
	case "tidy":
		return oneSheet(name, rest, report.Tidy)
	case "longest":
		return doLongest(rest)
	case "shift":
		return doShift(rest)
	case "merge":
		return doMerge(rest)
	case "pages":
		return doPages(rest)
	case "export":
		return doExport(rest)
	default:
		return nil, errs.New(errs.CodeUsage, "不认识的子命令 %q，可用的是 %s",
			name, strings.Join(names(), " "))
	}
}

// names lists every subcommand, in the order the help board lists them.
func names() []string {
	return []string{
		"version", "help", "codes", "sources", "overview", "rules", "cues", "check",
		"faults", "lint", "stats", "gaps", "longest", "tidy", "shift", "merge",
		"pages", "export",
	}
}

// bare refuses any option at all.
func bare(name string, rest []string) error {
	if len(rest) == 0 {
		return nil
	}
	return errs.New(errs.CodeUsage, "子命令 %s 不接受选项，却给了 %s", name, strings.Join(rest, " "))
}

// set builds a flag set that keeps its complaints to itself, so that every failure
// the tool reports goes through the one path.
func set(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	return fs
}

// parse reads the options and turns any complaint into a usage failure.
func parse(fs *flag.FlagSet, rest []string) error {
	if err := fs.Parse(rest); err != nil {
		return errs.Wrap(errs.CodeUsage, err, "子命令 %s 的选项无法解析", fs.Name())
	}
	if fs.NArg() > 0 {
		return errs.New(errs.CodeUsage, "子命令 %s 有多余的参数 %s",
			fs.Name(), strings.Join(fs.Args(), " "))
	}
	return nil
}

// oneSheet runs a board that takes a single sheet.
func oneSheet(name string, rest []string, board func(model.Sheet) []string) ([]string, error) {
	fs := set(name)
	which := fs.String("sheet", seed.IDBroadcast, "字幕稿编号")
	if err := parse(fs, rest); err != nil {
		return nil, err
	}
	sheet, err := seed.Find(*which)
	if err != nil {
		return nil, err
	}
	return board(sheet), nil
}

// doCheck runs the校对 board, and with -strict refuses a sheet that is not clean
// instead of printing the board.
func doCheck(rest []string) ([]string, error) {
	fs := set("check")
	which := fs.String("sheet", seed.IDBroadcast, "字幕稿编号")
	strict := fs.Bool("strict", false, "有问题就以规则失败退出，不打印清单")
	if err := parse(fs, rest); err != nil {
		return nil, err
	}
	sheet, err := seed.Find(*which)
	if err != nil {
		return nil, err
	}
	if *strict {
		if err := check.Refuse(sheet); err != nil {
			return nil, err
		}
		return []string{fmt.Sprintf("%s 全部合规", sheet.ID)}, nil
	}
	return report.Check(sheet), nil
}

// doRules lists the rule set, or one rule of it.
func doRules(rest []string) ([]string, error) {
	fs := set("rules")
	id := fs.String("id", "", "只看这一条规则")
	if err := parse(fs, rest); err != nil {
		return nil, err
	}
	if *id == "" {
		return report.Rules(), nil
	}
	one, ok := rules.Named(*id)
	if !ok {
		return nil, errs.New(errs.CodeNotFound, "没有编号为 %q 的规则，可用的是 %s",
			*id, strings.Join(rules.IDs(), " "))
	}
	parts := "—"
	if one.Compound() {
		parts = strings.Join(one.Parts, "+")
	}
	return []string{
		fmt.Sprintf("%s %s", one.ID, one.Name),
		fmt.Sprintf("限值 %d %s", one.Limit, one.Unit),
		fmt.Sprintf("组合 %s", parts),
		fmt.Sprintf("失败 %v", one.Err),
	}, nil
}

// doLongest lists the cues that stay on screen longest.
func doLongest(rest []string) ([]string, error) {
	fs := set("longest")
	which := fs.String("sheet", seed.IDBroadcast, "字幕稿编号")
	top := fs.Int("top", 3, "看前几条")
	if err := parse(fs, rest); err != nil {
		return nil, err
	}
	if *top < 1 {
		return nil, errs.New(errs.CodeUsage, "-top %d 不是正数", *top)
	}
	sheet, err := seed.Find(*which)
	if err != nil {
		return nil, err
	}
	return report.Longest(sheet, *top), nil
}

// doShift moves a whole sheet.
func doShift(rest []string) ([]string, error) {
	fs := set("shift")
	which := fs.String("sheet", seed.IDBroadcast, "字幕稿编号")
	by := fs.Int("by", 0, "平移的毫秒数，可以为负")
	if err := parse(fs, rest); err != nil {
		return nil, err
	}
	if *by == 0 {
		return nil, errs.New(errs.CodeUsage, "-by 不能是 0，平移 0 毫秒没有意义")
	}
	sheet, err := seed.Find(*which)
	if err != nil {
		return nil, err
	}
	return report.Shift(sheet, *by), nil
}

// doMerge merges two sheets.
func doMerge(rest []string) ([]string, error) {
	fs := set("merge")
	left := fs.String("a", seed.IDBroadcast, "第一份字幕稿")
	right := fs.String("b", seed.IDRevise, "第二份字幕稿")
	if err := parse(fs, rest); err != nil {
		return nil, err
	}
	if *left == *right {
		return nil, errs.New(errs.CodeUsage, "-a 与 -b 都是 %q，不能自己和自己合并", *left)
	}
	a, err := seed.Find(*left)
	if err != nil {
		return nil, err
	}
	b, err := seed.Find(*right)
	if err != nil {
		return nil, err
	}
	return report.Join(a, b)
}

// doPages cuts a sheet into pages.
func doPages(rest []string) ([]string, error) {
	fs := set("pages")
	which := fs.String("sheet", seed.IDBroadcast, "字幕稿编号")
	size := fs.Int("size", 5, "每页条数")
	if err := parse(fs, rest); err != nil {
		return nil, err
	}
	sheet, err := seed.Find(*which)
	if err != nil {
		return nil, err
	}
	return report.Pages(sheet, *size)
}

// doExport writes a sheet out page by page and reads the files back.
func doExport(rest []string) ([]string, error) {
	fs := set("export")
	which := fs.String("sheet", seed.IDBroadcast, "字幕稿编号")
	size := fs.Int("size", 5, "每页条数")
	if err := parse(fs, rest); err != nil {
		return nil, err
	}
	sheet, err := seed.Find(*which)
	if err != nil {
		return nil, err
	}
	return report.Export(sheet, *size)
}
