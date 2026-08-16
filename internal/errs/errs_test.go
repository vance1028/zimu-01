package errs_test

import (
	"errors"
	"fmt"
	"testing"

	"zimu/internal/errs"
)

func TestCodesAndExits(t *testing.T) {
	want := map[errs.Code]int{
		errs.CodeUsage:    2,
		errs.CodeNotFound: 3,
		errs.CodeParse:    4,
		errs.CodeRule:     5,
		errs.CodeIO:       6,
		errs.CodeMismatch: 7,
		errs.CodeInternal: 1,
	}
	codes := errs.Codes()
	if len(codes) != len(want) {
		t.Fatalf("码表有 %d 个，想要 %d 个", len(codes), len(want))
	}
	for _, code := range codes {
		if !errs.Known(code) {
			t.Errorf("%s 应当是已知码", code)
		}
		got := errs.ExitOf(errs.New(code, "x"))
		if got != want[code] {
			t.Errorf("%s 的退出状态是 %d，想要 %d", code, got, want[code])
		}
	}
	if errs.Known("NOPE") {
		t.Error("NOPE 不应当是已知码")
	}
	if errs.ExitOf(nil) != 0 {
		t.Error("没有失败时退出状态应当是 0")
	}
}

func TestNewFallsBackToInternal(t *testing.T) {
	err := errs.New("NOPE", "坏码")
	if errs.CodeOf(err) != errs.CodeInternal {
		t.Errorf("未知码应当落到 INTERNAL，得到 %s", errs.CodeOf(err))
	}
	if errs.ExitOf(err) != 1 {
		t.Errorf("INTERNAL 的退出状态应当是 1，得到 %d", errs.ExitOf(err))
	}
}

func TestWrapKeepsTheChain(t *testing.T) {
	bottom := errors.New("底层")
	middle := errs.Wrap(errs.CodeIO, bottom, "中层")
	top := errs.Wrap(errs.CodeMismatch, middle, "上层")

	if errs.Depth(top) != 3 {
		t.Errorf("链深是 %d，想要 3", errs.Depth(top))
	}
	if errs.Deepest(top) != bottom {
		t.Errorf("链底是 %v，想要 %v", errs.Deepest(top), bottom)
	}
	if !errors.Is(top, bottom) {
		t.Error("上层应当能匹配到底层")
	}
	if errs.CodeOf(top) != errs.CodeMismatch {
		t.Errorf("码是 %s，想要 MISMATCH", errs.CodeOf(top))
	}
	if got, want := top.Error(), "MISMATCH: 上层: IO: 中层: 底层"; got != want {
		t.Errorf("印出来是 %q，想要 %q", got, want)
	}
}

func TestWrapWithoutCause(t *testing.T) {
	err := errs.Wrap(errs.CodeParse, nil, "没有下层")
	if errs.Depth(err) != 1 {
		t.Errorf("链深是 %d，想要 1", errs.Depth(err))
	}
	if got, want := err.Error(), "PARSE: 没有下层"; got != want {
		t.Errorf("印出来是 %q，想要 %q", got, want)
	}
}

func TestIsBySentinel(t *testing.T) {
	err := errs.New(errs.CodeRule, "规则")
	if !errors.Is(err, errs.ErrRule) {
		t.Error("RULE 应当匹配它的哨兵")
	}
	if errors.Is(err, errs.ErrIO) {
		t.Error("RULE 不应当匹配 IO 的哨兵")
	}
	for _, code := range errs.Codes() {
		if !errors.Is(errs.New(code, "x"), errs.Sentinel(code)) {
			t.Errorf("%s 应当匹配自己的哨兵", code)
		}
	}
	if errs.Sentinel("NOPE") != errs.ErrInternal {
		t.Error("未知码的哨兵应当是 ErrInternal")
	}
}

func TestIsByKind(t *testing.T) {
	a := errs.New(errs.CodeIO, "甲")
	b := errs.New(errs.CodeIO, "乙")
	c := errs.New(errs.CodeParse, "丙")
	if !errors.Is(a, b) {
		t.Error("同码的两个失败应当算同类")
	}
	if errors.Is(a, c) {
		t.Error("不同码的两个失败不应当算同类")
	}
	if !errs.SameKind(a, b) || errs.SameKind(a, c) {
		t.Error("SameKind 与 Is 应当一致")
	}
	if !errs.SameKind(nil, nil) || errs.SameKind(nil, a) {
		t.Error("SameKind 对空值的处理不对")
	}
}

func TestCodeOfPlainError(t *testing.T) {
	if got := errs.CodeOf(errors.New("光秃秃的")); got != errs.CodeInternal {
		t.Errorf("普通失败的码是 %s，想要 INTERNAL", got)
	}
	if got := errs.CodeOf(nil); got != "" {
		t.Errorf("空失败的码是 %q，想要空", got)
	}
	if got := errs.CodeOf(fmt.Errorf("包住哨兵：%w", errs.ErrNotFound)); got != errs.CodeNotFound {
		t.Errorf("包住哨兵的码是 %s，想要 NOT_FOUND", got)
	}
}

func TestNilFaultMethods(t *testing.T) {
	var f *errs.Fault
	if f.Unwrap() != nil {
		t.Error("空 Fault 的 Unwrap 应当是 nil")
	}
	if f.Is(errs.ErrIO) {
		t.Error("空 Fault 不应当匹配任何东西")
	}
	real := &errs.Fault{Code: errs.CodeIO, What: "x"}
	if real.Is(nil) {
		t.Error("不应当匹配 nil")
	}
}

func TestTally(t *testing.T) {
	tally := errs.NewTally()
	tally.Add(nil)
	if tally.Total() != 0 || tally.Kinds() != 0 {
		t.Fatal("空的记数应当是零")
	}
	tally.Add(errs.New(errs.CodeIO, "a"))
	tally.Add(errs.New(errs.CodeIO, "b"))
	tally.Add(errs.New(errs.CodeParse, "c"))
	tally.Add(errs.New(errs.CodeRule, "d"))
	if tally.Total() != 4 {
		t.Errorf("合计是 %d，想要 4", tally.Total())
	}
	if tally.Kinds() != 3 {
		t.Errorf("种类是 %d，想要 3", tally.Kinds())
	}
	if tally.Count(errs.CodeIO) != 2 {
		t.Errorf("IO 是 %d，想要 2", tally.Count(errs.CodeIO))
	}
	lines := tally.Lines()
	want := []string{"IO 2", "PARSE 1", "RULE 1"}
	if len(lines) != len(want) {
		t.Fatalf("记数有 %d 行：%v", len(lines), lines)
	}
	for i := range want {
		if lines[i] != want[i] {
			t.Errorf("第 %d 行是 %q，想要 %q", i, lines[i], want[i])
		}
	}
}
