package model_test

import (
	"testing"
	"time"

	"zimu/internal/model"
)

// The programme this whole file is about: 2026-08-16 12:00:00 UTC, which is the
// same moment as 20:00 in Beijing, 21:00 in Tokyo and 05:00 in Los Angeles.
var (
	beijing = time.FixedZone("CST", 8*3600)
	tokyo   = time.FixedZone("JST", 9*3600)
	angeles = time.FixedZone("PDT", -7*3600)
	kolkata = time.FixedZone("IST", 5*3600+1800)
	kabul   = time.FixedZone("AFT", 4*3600+1800)
)

// pinned builds a sheet pinned to one instant, written in the given zone.
func pinned(id string, when time.Time, zone *time.Location) model.Sheet {
	return model.Sheet{
		ID:     id,
		Title:  id + " 稿",
		Lang:   "zh-CN",
		Anchor: when.In(zone),
		Cues: []model.Cue{{
			Index: 1,
			Start: time.Second,
			End:   3 * time.Second,
			Lines: []string{"一条"},
		}},
	}
}

func TestAnchorSameInstantInAnyZoneIsOneProgramme(t *testing.T) {
	when := time.Date(2026, 8, 16, 12, 0, 0, 0, time.UTC)
	zones := []*time.Location{time.UTC, beijing, tokyo, angeles, kolkata, kabul}

	// Every pair of zones names the same moment, so every pair has to come back as
	// the same programme. Half-hour and three-quarter-hour offsets are in the list
	// because an offset that is not a whole number of hours is exactly where a
	// comparison that looks at the written-down reading goes wrong most quietly.
	for _, left := range zones {
		for _, right := range zones {
			a := pinned("a", when, left)
			b := pinned("b", when, right)
			if !model.SameAnchor(a, b) {
				t.Errorf("%s 与 %s 写的是同一时刻（%s / %s），应当算同一个节目",
					left, right, a.AnchorText(), b.AnchorText())
			}
		}
	}
}

func TestAnchorDifferentInstantsAreDifferentProgrammes(t *testing.T) {
	when := time.Date(2026, 8, 16, 12, 0, 0, 0, time.UTC)
	later := when.Add(24 * time.Hour)
	slightly := when.Add(time.Millisecond)

	a := pinned("a", when, beijing)
	if model.SameAnchor(a, pinned("b", later, beijing)) {
		t.Error("差一天的两份稿不应当算同一个节目")
	}
	if model.SameAnchor(a, pinned("b", later, tokyo)) {
		t.Error("差一天、又换了时区的两份稿不应当算同一个节目")
	}
	if model.SameAnchor(a, pinned("b", slightly, beijing)) {
		t.Error("差一毫秒的两份稿不应当算同一个节目")
	}
}

func TestAnchorSameValueIsAlsoOneProgramme(t *testing.T) {
	// The control: two sheets holding the very same value. Whatever a comparison
	// does, it has to get this one right, so a failure here means something other
	// than the zone handling is broken.
	when := time.Date(2026, 8, 16, 20, 0, 0, 0, beijing)
	if !model.SameAnchor(pinned("a", when, beijing), pinned("b", when, beijing)) {
		t.Error("两份写法完全相同的稿应当算同一个节目")
	}
}

func TestAnchorGroupsPutOneProgrammeInOneGroup(t *testing.T) {
	when := time.Date(2026, 8, 16, 12, 0, 0, 0, time.UTC)
	other := when.Add(24 * time.Hour)

	sheets := []model.Sheet{
		pinned("bj", when, beijing),
		pinned("next", other, beijing),
		pinned("utc", when, time.UTC),
		pinned("tokyo", when, tokyo),
		pinned("next-utc", other, time.UTC),
	}
	got := model.AnchorGroups(sheets)
	want := []int{1, 2, 1, 1, 2}
	if len(got) != len(want) {
		t.Fatalf("分组有 %d 个，想要 %d 个：%v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("%s 分在第 %d 组，想要第 %d 组（基准 %s）",
				sheets[i].ID, got[i], want[i], sheets[i].AnchorText())
		}
	}
	if n := model.CountGroups(sheets); n != 2 {
		t.Errorf("一共 %d 组，想要 2 组：五份稿只写了两个时刻", n)
	}
}

func TestAnchorGroupsGrowOneGroupPerInstant(t *testing.T) {
	// Walk the length: one instant written in n zones has to stay one group no
	// matter how many zones are in the list, and adding one more instant has to add
	// exactly one group. Counting group by group is what catches a comparison that
	// happens to be right for two sheets and wrong for three.
	when := time.Date(2026, 8, 16, 12, 0, 0, 0, time.UTC)
	zones := []*time.Location{time.UTC, beijing, tokyo, angeles, kolkata, kabul}

	for n := 1; n <= len(zones); n++ {
		sheets := make([]model.Sheet, 0, n+1)
		for i := 0; i < n; i++ {
			sheets = append(sheets, pinned("s", when, zones[i]))
		}
		if got := model.CountGroups(sheets); got != 1 {
			t.Errorf("同一时刻写在 %d 个时区里分成了 %d 组，想要 1 组", n, got)
		}
		sheets = append(sheets, pinned("other", when.Add(time.Hour), zones[0]))
		if got := model.CountGroups(sheets); got != 2 {
			t.Errorf("%d 个时区加上另一个时刻分成了 %d 组，想要 2 组", n, got)
		}
	}
}

func TestAnchorGroupsOnAnEmptyList(t *testing.T) {
	if got := model.CountGroups(nil); got != 0 {
		t.Errorf("没有稿时应当是 0 组，得到 %d", got)
	}
	if got := model.AnchorGroups(nil); len(got) != 0 {
		t.Errorf("没有稿时分组应当是空的，得到 %v", got)
	}
}
