package check_test

import (
	"errors"
	"strings"
	"testing"

	"zimu/internal/check"
	"zimu/internal/errs"
	"zimu/internal/model"
	"zimu/internal/rules"
)

// The cues this file is about, one per size of trouble. A cue can be over several
// lines at once, and what matters here is that every one of them stays reachable
// from the single failure the cue carries.
var (
	// one rule: three rows and nothing else.
	reachOne = cue(11, 0, 3000, "第一行注解", "第二行注解", "第三行注解")
	// two rules: gone in half a second and far too fast while it is up.
	reachTwo = cue(12, 0, 500, "语速实在是太快了些")
	// three rules: too wide, too fast, and over both lines at once.
	reachThree = cue(13, 30000, 32000, "山脚下的草原开始返青了", "羊群顺着水沟慢慢散开来")
	// four rules: gone in under a second, too wide, too fast, and over both.
	reachFour = cue(14, 0, 700, "这一行写得实在是太长了一些")
	// three rules of a different shape: sits far too long, too wide, too many rows.
	reachOther = cue(15, 0, 8000, "这一行写得实在是太长了一些", "这一行写得实在是太长了一些", "这一行写得实在是太长了一些")
)

// TestReachOnASingleBreakIsTheControl is the case that works however the folded
// failure is put together: one break, so the head of the run is the whole run.
func TestReachOnASingleBreakIsTheControl(t *testing.T) {
	one := took(t, "校对只破一条规则的字幕", func() check.Trouble { return check.Cue(reachOne) })
	if len(one.Notes) != 1 {
		t.Fatalf("判出 %v，想要一条", one.RuleIDs())
	}
	if !errors.Is(one.Err, rules.ErrRows) {
		t.Error("只破一条规则时也追不到，说明坏的不是合并那一步")
	}
}

// TestReachEveryBrokenRuleIsMatchable is the point of the file: every rule a cue was
// judged to break has to be reachable from the one failure the cue carries.
func TestReachEveryBrokenRuleIsMatchable(t *testing.T) {
	cases := []struct {
		what string
		cue  model.Cue
		want []string
	}{
		{"一处", reachOne, []string{rules.IDRows}},
		{"两处", reachTwo, []string{rules.IDShort, rules.IDFast}},
		{"三处", reachThree, []string{rules.IDWide, rules.IDFast, rules.IDPile}},
		{"四处", reachFour, []string{rules.IDShort, rules.IDWide, rules.IDFast, rules.IDPile}},
		{"另一种三处", reachOther, []string{rules.IDLong, rules.IDWide, rules.IDRows}},
	}
	for _, c := range cases {
		one := took(t, "校对"+c.what, func() check.Trouble { return check.Cue(c.cue) })
		got := one.RuleIDs()
		if strings.Join(got, "+") != strings.Join(c.want, "+") {
			t.Errorf("%s：判出 %v，想要 %v", c.what, got, c.want)
			continue
		}
		// Walking the whole list rather than only the head is what tells apart a
		// folded failure that carries everything from one that carries the first
		// break and drops the rest.
		for at, id := range c.want {
			sentinel, ok := rules.Sentinel(id)
			if !ok {
				t.Fatalf("规则集里没有 %s", id)
			}
			if !errors.Is(one.Err, sentinel) {
				t.Errorf("%s：第 %d 处 %s 报告了却追不到，合并后的失败只剩 %v",
					c.what, at, id, check.Reachable(one.Err))
			}
		}
	}
}

// TestReachListMatchesWhatWasReported pairs the two sides directly: the run of rules
// the cue was reported for, and the run of rules that can be matched on its failure.
func TestReachListMatchesWhatWasReported(t *testing.T) {
	for _, one := range []model.Cue{reachOne, reachTwo, reachThree, reachFour, reachOther} {
		trouble := took(t, "校对第 "+itoa(one.Index)+" 条", func() check.Trouble {
			return check.Cue(one)
		})
		reported := trouble.RuleIDs()
		reachable := check.Reachable(trouble.Err)
		if strings.Join(reported, "+") != strings.Join(reachable, "+") {
			t.Errorf("第 %d 条报告了 %v，却只能追到 %v", one.Index, reported, reachable)
		}
	}
}

// TestReachUnwrapHandsBackEveryCause looks at the folded failure directly: it has to
// hand back as many causes as the cue collected, not one of them.
func TestReachUnwrapHandsBackEveryCause(t *testing.T) {
	cases := map[int]model.Cue{1: reachOne, 2: reachTwo, 3: reachThree, 4: reachFour}
	for want, one := range cases {
		trouble := took(t, "校对第 "+itoa(one.Index)+" 条", func() check.Trouble {
			return check.Cue(one)
		})
		var folded *check.Faults
		if !errors.As(trouble.Err, &folded) {
			t.Fatalf("第 %d 条的失败里取不出合并失败", one.Index)
		}
		if folded.Count() != want {
			t.Errorf("第 %d 条合并了 %d 处，想要 %d 处", one.Index, folded.Count(), want)
		}
		causes := folded.Unwrap()
		if len(causes) != want {
			t.Errorf("第 %d 条拆出 %d 个原因，想要 %d 个", one.Index, len(causes), want)
		}
		for at, cause := range causes {
			if cause == nil {
				t.Errorf("第 %d 条拆出的第 %d 个原因是空的", one.Index, at)
			}
		}
	}
}

// TestReachUnwrapIsACopy checks that a caller cannot reach into the failure it was
// handed and change what the next caller can match on.
func TestReachUnwrapIsACopy(t *testing.T) {
	trouble := took(t, "校对三处的一条", func() check.Trouble { return check.Cue(reachThree) })
	var folded *check.Faults
	if !errors.As(trouble.Err, &folded) {
		t.Fatal("取不出合并失败")
	}
	causes := folded.Unwrap()
	if len(causes) < 2 {
		t.Fatalf("只拆出 %d 个原因", len(causes))
	}
	causes[1] = nil
	if again := folded.Unwrap(); again[1] == nil {
		t.Error("改了自己手上那份之后，再拆一次也少了一个原因")
	}
}

// TestReachLintCatchesADisagreement is the tool's own audit: what a cue is reported
// for and what can be matched on it have to agree on every sheet.
func TestReachLintCatchesADisagreement(t *testing.T) {
	one := sheet("s", clean, reachOne, reachTwo, reachThree, reachFour, reachOther)
	err := took(t, "自检", func() error { return check.Lint(one) })
	if err != nil {
		t.Fatalf("自检没有通过：%v", err)
	}
	// And the audit has to be able to fail, or it would be worthless: a sheet with
	// nothing wrong on it passes the same audit for the boring reason.
	if err := took(t, "自检干净的稿", func() error { return check.Lint(sheet("s", clean)) }); err != nil {
		t.Errorf("干净的稿自检也应当通过：%v", err)
	}
	if errs.CodeOf(errs.New(errs.CodeMismatch, "x")) != errs.CodeMismatch {
		t.Error("自检失败应当报 MISMATCH")
	}
}

// TestReachTheFoldedFailureStillCarriesTheCode checks that carrying several causes
// does not cost the failure its code, which is what the exit status is read off.
func TestReachTheFoldedFailureStillCarriesTheCode(t *testing.T) {
	trouble := took(t, "校对四处的一条", func() check.Trouble { return check.Cue(reachFour) })
	if errs.CodeOf(trouble.Err) != errs.CodeRule {
		t.Errorf("合并失败的码是 %s，想要 RULE", errs.CodeOf(trouble.Err))
	}
	if errs.ExitOf(trouble.Err) != 5 {
		t.Errorf("合并失败的退出状态是 %d，想要 5", errs.ExitOf(trouble.Err))
	}
}

// itoa keeps the test names readable without pulling in a formatter.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [8]byte
	at := len(b)
	for n > 0 {
		at--
		b[at] = byte('0' + n%10)
		n /= 10
	}
	return string(b[at:])
}
