package rules_test

import (
	"testing"
	"time"

	"zimu/internal/model"
	"zimu/internal/rules"
)

// cue builds a cue from milliseconds and lines.
func cue(startMS, endMS int, lines ...string) model.Cue {
	return model.Cue{
		Index: 1,
		Start: time.Duration(startMS) * time.Millisecond,
		End:   time.Duration(endMS) * time.Millisecond,
		Lines: lines,
	}
}

// rule looks one rule up through the watchdog.
func rule(t *testing.T, id string) rules.Rule {
	t.Helper()
	one := took(t, "查规则 "+id, func() rules.Rule {
		found, ok := rules.Named(id)
		if !ok {
			return rules.Rule{}
		}
		return found
	})
	if one.ID == "" {
		t.Fatalf("规则集里没有 %s", id)
	}
	return one
}

func TestLimitsAreWhatTheRulesCompareAgainst(t *testing.T) {
	cases := map[string]int{
		rules.IDOrder: 0,
		rules.IDShort: rules.HoldFloorMS,
		rules.IDLong:  rules.HoldCeilMS,
		rules.IDWide:  rules.LineCells,
		rules.IDRows:  rules.RowCount,
		rules.IDFast:  rules.RateTenths,
	}
	for id, want := range cases {
		if got := rule(t, id).Limit; got != want {
			t.Errorf("%s 的限值是 %d，想要 %d", id, got, want)
		}
	}
}

func TestOrderFiresOnlyWhenTheEndIsNotAfterTheStart(t *testing.T) {
	one := rule(t, rules.IDOrder)
	if broken, got := one.Broken(cue(1000, 3000, "正常")); broken || got != 2000 {
		t.Errorf("正常的一条被判倒挂：%v/%d", broken, got)
	}
	if broken, _ := one.Broken(cue(1000, 1000, "首尾相同")); !broken {
		t.Error("首尾相同应当算倒挂")
	}
	if broken, got := one.Broken(cue(3000, 1000, "倒挂")); !broken || got != -2000 {
		t.Errorf("倒挂的一条判成 %v/%d", broken, got)
	}
}

func TestShortAndLong(t *testing.T) {
	short := rule(t, rules.IDShort)
	long := rule(t, rules.IDLong)

	if broken, _ := short.Broken(cue(0, rules.HoldFloorMS-1, "短")); !broken {
		t.Error("差一毫秒就到下限的一条应当算过短")
	}
	if broken, _ := short.Broken(cue(0, rules.HoldFloorMS, "刚好")); broken {
		t.Error("刚好到下限的一条不应当算过短")
	}
	if broken, _ := short.Broken(cue(1000, 1000, "停留为零")); broken {
		t.Error("停留为零的一条归倒挂管，不该再算过短")
	}
	if broken, _ := long.Broken(cue(0, rules.HoldCeilMS, "刚好")); broken {
		t.Error("刚好到上限的一条不应当算过长")
	}
	if broken, got := long.Broken(cue(0, rules.HoldCeilMS+1, "长")); !broken || got != rules.HoldCeilMS+1 {
		t.Errorf("超上限一毫秒判成 %v/%d", broken, got)
	}
}

func TestWideCountsCellsNotCharacters(t *testing.T) {
	one := rule(t, rules.IDWide)
	// 十个汉字正好二十格，是限值本身；十一个汉字二十二格，过宽。
	if broken, got := one.Broken(cue(0, 5000, "雪线以上是另一个世界")); broken || got != 20 {
		t.Errorf("二十格的一行判成 %v/%d", broken, got)
	}
	if broken, got := one.Broken(cue(0, 5000, "雪线以上是另一个世界了")); !broken || got != 22 {
		t.Errorf("二十二格的一行判成 %v/%d", broken, got)
	}
	// 二十个 ASCII 字符也是二十格。
	if broken, got := one.Broken(cue(0, 5000, "Thanks for watching.")); broken || got != 20 {
		t.Errorf("二十个字符的一行判成 %v/%d", broken, got)
	}
}

func TestRowsCountsOnlyLinesWithSomethingOnThem(t *testing.T) {
	one := rule(t, rules.IDRows)
	if broken, got := one.Broken(cue(0, 3000, "一", "二")); broken || got != 2 {
		t.Errorf("两行判成 %v/%d", broken, got)
	}
	if broken, got := one.Broken(cue(0, 3000, "一", "", "二", "   ")); broken || got != 2 {
		t.Errorf("两行加空行判成 %v/%d", broken, got)
	}
	if broken, got := one.Broken(cue(0, 3000, "一", "二", "三")); !broken || got != 3 {
		t.Errorf("三行判成 %v/%d", broken, got)
	}
}

func TestFast(t *testing.T) {
	one := rule(t, rules.IDFast)
	// 十八格 / 0.8 秒 = 225 十分之一，过快。
	if broken, got := one.Broken(cue(0, 800, "语速实在是太快了些")); !broken || got != 225 {
		t.Errorf("过快的一条判成 %v/%d", broken, got)
	}
	// 二十格 / 一秒 = 200 十分之一，正好在限值上。
	if broken, got := one.Broken(cue(0, 1000, "雪线以上是另一个世界")); broken || got != 200 {
		t.Errorf("正好到限值的一条判成 %v/%d", broken, got)
	}
	if broken, _ := one.Broken(cue(1000, 1000, "停留为零")); broken {
		t.Error("停留为零的一条算不出语速，不该判过快")
	}
}

func TestSentinelsAreOnePerRule(t *testing.T) {
	seen := map[error]string{}
	for _, id := range took(t, "列出编号", rules.IDs) {
		one := rule(t, id)
		if one.Err == nil {
			t.Errorf("%s 没有对应的失败", id)
			continue
		}
		if other, ok := seen[one.Err]; ok {
			t.Errorf("%s 与 %s 共用了同一个失败", id, other)
		}
		seen[one.Err] = id
		got := took(t, "查哨兵 "+id, func() error {
			e, _ := rules.Sentinel(id)
			return e
		})
		if got != one.Err {
			t.Errorf("%s 的哨兵不一致", id)
		}
	}
}

func TestNamedAndSentinelOnSomethingUnknown(t *testing.T) {
	if took(t, "查不存在的规则", func() bool {
		_, found := rules.Named("R-NOPE")
		return found
	}) {
		t.Error("不存在的规则不应当找到")
	}
	if took(t, "查不存在的哨兵", func() bool {
		_, found := rules.Sentinel("R-NOPE")
		return found
	}) {
		t.Error("不存在的规则不应当有哨兵")
	}
}

func TestZeroRuleJudgesNothing(t *testing.T) {
	var empty rules.Rule
	if broken, got := empty.Broken(cue(0, 1000, "x")); broken || got != 0 {
		t.Errorf("空规则判成 %v/%d", broken, got)
	}
	if empty.Compound() {
		t.Error("空规则不是组合规则")
	}
}
