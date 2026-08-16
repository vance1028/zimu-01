package seed_test

import (
	"testing"
	"time"

	"zimu/internal/errs"
	"zimu/internal/model"
	"zimu/internal/seed"
)

func TestLibraryBuilds(t *testing.T) {
	all, err := seed.Library()
	if err != nil {
		t.Fatalf("内置字幕稿建不起来：%v", err)
	}
	if len(all) != seed.Count() {
		t.Fatalf("建出 %d 份，报出 %d 份", len(all), seed.Count())
	}
	if len(all) != 3 {
		t.Fatalf("建出 %d 份，想要 3 份", len(all))
	}
	want := []string{seed.IDBroadcast, seed.IDEnglish, seed.IDRevise}
	for i, id := range want {
		if all[i].ID != id {
			t.Errorf("第 %d 份是 %q，想要 %q", i, all[i].ID, id)
		}
		if all[i].Title == "" || all[i].Lang == "" {
			t.Errorf("%s 的表头不全：%+v", id, all[i])
		}
		if all[i].Len() == 0 {
			t.Errorf("%s 一条字幕也没有", id)
		}
	}
	if got := seed.IDs(); len(got) != 3 || got[0] != want[0] {
		t.Errorf("编号表是 %v", got)
	}
}

func TestCueCounts(t *testing.T) {
	want := map[string]int{seed.IDBroadcast: 13, seed.IDEnglish: 6, seed.IDRevise: 5}
	for id, n := range want {
		one, err := seed.Find(id)
		if err != nil {
			t.Errorf("找不到 %s：%v", id, err)
			continue
		}
		if one.Len() != n {
			t.Errorf("%s 有 %d 条，想要 %d 条", id, one.Len(), n)
		}
	}
}

func TestFindOnSomethingUnknown(t *testing.T) {
	_, err := seed.Find("nope")
	if err == nil {
		t.Fatal("不存在的编号应当找不到")
	}
	if errs.CodeOf(err) != errs.CodeNotFound {
		t.Errorf("失败码是 %s，想要 NOT_FOUND", errs.CodeOf(err))
	}
	if errs.ExitOf(err) != 3 {
		t.Errorf("退出状态是 %d，想要 3", errs.ExitOf(err))
	}
}

func TestBroadcastAndReviseArePinnedToOneInstant(t *testing.T) {
	all, err := seed.Library()
	if err != nil {
		t.Fatalf("内置字幕稿建不起来：%v", err)
	}
	zh, en, revise := all[0], all[1], all[2]

	if !model.SameAnchor(zh, revise) {
		t.Errorf("播出版与补录版应当是同一个节目：%s / %s", zh.AnchorText(), revise.AnchorText())
	}
	if model.SameAnchor(zh, en) {
		t.Error("播出版与英文轨不是同一个节目")
	}
	// 两份稿写的是同一时刻，但写法不同，这正是这份库要试的东西。
	if zh.AnchorText() == revise.AnchorText() {
		t.Error("播出版与补录版应当用不同的时区写法记同一时刻")
	}
	if got := model.CountGroups(all); got != 2 {
		t.Errorf("三份稿分成 %d 组，想要 2 组", got)
	}
	if got := model.AnchorGroups(all); len(got) != 3 || got[0] != 1 || got[1] != 2 || got[2] != 1 {
		t.Errorf("分组是 %v，想要 [1 2 1]", got)
	}
}

func TestAnchorsAreWrittenAsExpected(t *testing.T) {
	cases := map[string]string{
		seed.IDBroadcast: "2026-08-16 20:00:00 +08:00",
		seed.IDEnglish:   "2026-08-17 20:00:00 +08:00",
		seed.IDRevise:    "2026-08-16 12:00:00 +00:00",
	}
	for id, want := range cases {
		one, err := seed.Find(id)
		if err != nil {
			t.Errorf("找不到 %s：%v", id, err)
			continue
		}
		if got := one.AnchorText(); got != want {
			t.Errorf("%s 的基准写成 %q，想要 %q", id, got, want)
		}
	}
}

func TestBroadcastCarriesEveryShapeOfFault(t *testing.T) {
	zh, err := seed.Find(seed.IDBroadcast)
	if err != nil {
		t.Fatalf("找不到播出版：%v", err)
	}
	find := func(index int) model.Cue {
		one, ok := zh.Find(index)
		if !ok {
			t.Fatalf("播出版没有第 %d 条", index)
		}
		return one
	}
	// 第 3 条一闪而过，第 4 条压得太久，第 5 条时间码倒挂。
	if got := find(3).Hold(); got != 400*time.Millisecond {
		t.Errorf("第 3 条停留 %v，想要 0.4s", got)
	}
	if got := find(4).Hold(); got != 9*time.Second {
		t.Errorf("第 4 条停留 %v，想要 9s", got)
	}
	if got := find(5).Hold(); got != 0 {
		t.Errorf("第 5 条停留 %v，想要 0", got)
	}
	// 第 6 条单行过宽，第 7 条语速过快，第 8 条三行。
	if got := find(6).Widest(); got != 26 {
		t.Errorf("第 6 条最宽 %d 格，想要 26 格", got)
	}
	if got := find(7).Rate(); got != 225 {
		t.Errorf("第 7 条语速 %d，想要 225", got)
	}
	if got := find(8).Rows(); got != 3 {
		t.Errorf("第 8 条 %d 行，想要 3 行", got)
	}
	// 第 9 条又宽又快，是全库唯一同时越过两条线的一条。
	nine := find(9)
	if nine.Widest() != 22 || nine.Rate() != 220 || nine.Rows() != 2 {
		t.Errorf("第 9 条是 %d 格 / 语速 %d / %d 行", nine.Widest(), nine.Rate(), nine.Rows())
	}
}

func TestBroadcastHasAnOverlapAndAnOutOfOrderPair(t *testing.T) {
	zh, err := seed.Find(seed.IDBroadcast)
	if err != nil {
		t.Fatalf("找不到播出版：%v", err)
	}
	backwards := 0
	overlaps := 0
	for i := 1; i < zh.Len(); i++ {
		if zh.Cues[i].Start < zh.Cues[i-1].Start {
			backwards++
		}
	}
	ordered := zh.Clone()
	model.SortCues(ordered.Cues)
	for i := 1; i < len(ordered.Cues); i++ {
		if ordered.Cues[i].Start < ordered.Cues[i-1].End {
			overlaps++
		}
	}
	if backwards != 1 {
		t.Errorf("稿上有 %d 处顺序颠倒，想要 1 处", backwards)
	}
	if overlaps != 1 {
		t.Errorf("排好序后有 %d 处重叠，想要 1 处", overlaps)
	}
}

func TestEnglishIsMeasuredInTheSameCells(t *testing.T) {
	en, err := seed.Find(seed.IDEnglish)
	if err != nil {
		t.Fatalf("找不到英文轨：%v", err)
	}
	two, ok := en.Find(2)
	if !ok {
		t.Fatal("英文轨没有第 2 条")
	}
	if got := two.Widest(); got != 25 {
		t.Errorf("英文轨第 2 条最宽 %d 格，想要 25 格", got)
	}
	six, ok := en.Find(6)
	if !ok {
		t.Fatal("英文轨没有第 6 条")
	}
	if got := six.Widest(); got != 20 {
		t.Errorf("英文轨第 6 条最宽 %d 格，想要正好 20 格", got)
	}
}

func TestSpeakersAreRead(t *testing.T) {
	zh, err := seed.Find(seed.IDBroadcast)
	if err != nil {
		t.Fatalf("找不到播出版：%v", err)
	}
	one, _ := zh.Find(1)
	if one.Speaker != "解说" {
		t.Errorf("第 1 条的说话人是 %q，想要 %q", one.Speaker, "解说")
	}
	nine, _ := zh.Find(9)
	if nine.Speaker != "牧民" {
		t.Errorf("第 9 条的说话人是 %q，想要 %q", nine.Speaker, "牧民")
	}
	eight, _ := zh.Find(8)
	if eight.Speaker != "" {
		t.Errorf("第 8 条不该有说话人，得到 %q", eight.Speaker)
	}
}

func TestLibraryIsBuiltFreshEveryTime(t *testing.T) {
	first, err := seed.Library()
	if err != nil {
		t.Fatalf("内置字幕稿建不起来：%v", err)
	}
	first[0].Cues[0].Lines[0] = "改过"
	second, err := seed.Library()
	if err != nil {
		t.Fatalf("内置字幕稿建不起来：%v", err)
	}
	if second[0].Cues[0].Lines[0] == "改过" {
		t.Error("改了手上那一份，再建一次也跟着变了")
	}
}
