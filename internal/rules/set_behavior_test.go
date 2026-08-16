package rules_test

import (
	"sync"
	"testing"
	"time"

	"zimu/internal/model"
	"zimu/internal/rules"
)

// TestSetTurnsUpAtAll is the plainest thing that can be asked of the rule set: ask
// for it once and get it. It goes through the watchdog because the set is built once
// behind a guard, and a build that comes back through the front door leaves the very
// first caller waiting with nothing to wait for.
func TestSetTurnsUpAtAll(t *testing.T) {
	set := took(t, "第一次取规则集", rules.Set)
	if len(set) == 0 {
		t.Fatal("规则集是空的")
	}
}

// TestSetHoldsEveryRuleInOrder pins the whole set down: which rules, in which order,
// with which limits.
func TestSetHoldsEveryRuleInOrder(t *testing.T) {
	set := took(t, "取规则集", rules.Set)
	want := []string{
		rules.IDOrder, rules.IDShort, rules.IDLong,
		rules.IDWide, rules.IDRows, rules.IDFast, rules.IDPile,
	}
	if len(set) != len(want) {
		t.Fatalf("规则集有 %d 条，想要 %d 条", len(set), len(want))
	}
	for i, id := range want {
		if set[i].ID != id {
			t.Errorf("第 %d 条是 %s，想要 %s", i, set[i].ID, id)
		}
		if set[i].Name == "" {
			t.Errorf("%s 没有名字", set[i].ID)
		}
		if set[i].Unit == "" {
			t.Errorf("%s 没有单位", set[i].ID)
		}
		if set[i].Err == nil {
			t.Errorf("%s 没有对应的失败", set[i].ID)
		}
	}
	if got := took(t, "数规则条数", rules.Count); got != len(want) {
		t.Errorf("规则条数是 %d，想要 %d", got, len(want))
	}
}

// TestSetIsBuiltFromTheRunAlreadyInHand is the point of the whole file: the one rule
// that is put together out of other rules has to get its parts from inside the
// build. Getting them by asking for the set again would come back to the guard that
// is running the build, so this test only finishes at all when the parts came from
// the run already in hand.
func TestSetIsBuiltFromTheRunAlreadyInHand(t *testing.T) {
	pile := took(t, "取组合规则", func() rules.Rule {
		one, _ := rules.Named(rules.IDPile)
		return one
	})
	if pile.ID != rules.IDPile {
		t.Fatalf("组合规则是 %q", pile.ID)
	}
	if !pile.Compound() {
		t.Fatal("组合规则应当报出自己是由别的规则拼起来的")
	}
	want := []string{rules.IDWide, rules.IDFast}
	if len(pile.Parts) != len(want) {
		t.Fatalf("组合规则由 %d 条拼成 %v，想要 %d 条 %v",
			len(pile.Parts), pile.Parts, len(want), want)
	}
	for i := range want {
		if pile.Parts[i] != want[i] {
			t.Errorf("第 %d 个部件是 %s，想要 %s", i, pile.Parts[i], want[i])
		}
	}
	if pile.Limit != len(want) {
		t.Errorf("组合规则的限值是 %d，想要 %d", pile.Limit, len(want))
	}
}

// TestSetCompoundRuleFiresOnlyWhenEveryPartFires checks that the parts the build
// picked up are the working rules and not empty shells: a part that came back empty
// would judge nothing, and the compound rule would never fire.
func TestSetCompoundRuleFiresOnlyWhenEveryPartFires(t *testing.T) {
	pile := took(t, "取组合规则", func() rules.Rule {
		one, _ := rules.Named(rules.IDPile)
		return one
	})
	cases := []struct {
		what string
		cue  model.Cue
		want bool
		hit  int
	}{
		{
			"又宽又快",
			model.Cue{Index: 1, Start: 0, End: 2000 * time.Millisecond,
				Lines: []string{"山脚下的草原开始返青了", "羊群顺着水沟慢慢散开来"}},
			true, 2,
		},
		{
			"只宽不快",
			model.Cue{Index: 2, Start: 0, End: 5000 * time.Millisecond,
				Lines: []string{"这一行写得实在是太长了一些"}},
			false, 1,
		},
		{
			"只快不宽",
			model.Cue{Index: 3, Start: 0, End: 800 * time.Millisecond,
				Lines: []string{"语速实在是太快了些"}},
			false, 1,
		},
		{
			"既不宽也不快",
			model.Cue{Index: 4, Start: 0, End: 3000 * time.Millisecond,
				Lines: []string{"牧民把羊群赶上了山"}},
			false, 0,
		},
	}
	for _, c := range cases {
		broken, hit := pile.Broken(c.cue)
		if broken != c.want || hit != c.hit {
			t.Errorf("%s 判成 %v/%d，想要 %v/%d", c.what, broken, hit, c.want, c.hit)
		}
	}
}

// TestSetHandsOutACopy checks that what a caller gets cannot reach the set
// everything else is judging against.
func TestSetHandsOutACopy(t *testing.T) {
	first := took(t, "第一次取规则集", rules.Set)
	first[0] = rules.Rule{ID: "R-TAMPER"}
	second := took(t, "第二次取规则集", rules.Set)
	if second[0].ID != rules.IDOrder {
		t.Errorf("改了自己手上那份之后，再取回来第一条变成了 %s", second[0].ID)
	}
}

// TestSetIsTheSameSetEveryTime checks that repeated asks give the same set, which is
// what building it once is for.
func TestSetIsTheSameSetEveryTime(t *testing.T) {
	first := took(t, "第一次列出编号", rules.IDs)
	for round := 0; round < 5; round++ {
		again := took(t, "再列一次编号", rules.IDs)
		if len(again) != len(first) {
			t.Fatalf("第 %d 轮列出 %d 条，第一轮是 %d 条", round, len(again), len(first))
		}
		for i := range first {
			if again[i] != first[i] {
				t.Errorf("第 %d 轮第 %d 条是 %s，第一轮是 %s", round, i, again[i], first[i])
			}
		}
	}
}

// TestSetSurvivesManyCallersAtOnce asks for the set from a crowd of goroutines. A
// build that finishes is shared by all of them; a build that cannot finish holds
// every one of them, so this is where a guard problem shows up as a whole crowd
// waiting rather than one caller.
func TestSetSurvivesManyCallersAtOnce(t *testing.T) {
	const crowd = 16
	counts := took(t, "十六个调用方同时取规则集", func() []int {
		out := make([]int, crowd)
		var wg sync.WaitGroup
		for i := 0; i < crowd; i++ {
			wg.Add(1)
			go func(at int) {
				defer wg.Done()
				out[at] = len(rules.Set())
			}(i)
		}
		wg.Wait()
		return out
	})
	for i, n := range counts {
		if n != 7 {
			t.Errorf("第 %d 个调用方拿到 %d 条规则，想要 7 条", i, n)
		}
	}
}
