package split_test

import (
	"testing"
	"time"

	"zimu/internal/errs"
	"zimu/internal/model"
	"zimu/internal/split"
)

// sheetOf builds a sheet of n cues, each one second long, numbered from 1.
func sheetOf(n int) model.Sheet {
	cues := make([]model.Cue, 0, n)
	for i := 1; i <= n; i++ {
		cues = append(cues, model.Cue{
			Index: i,
			Start: time.Duration(i) * time.Second,
			End:   time.Duration(i)*time.Second + 800*time.Millisecond,
			Lines: []string{"第 " + itoa(i) + " 条"},
		})
	}
	return model.Sheet{
		ID:     "s",
		Title:  "试稿",
		Lang:   "zh-CN",
		Anchor: time.Date(2026, 8, 16, 20, 0, 0, 0, time.FixedZone("CST", 8*3600)),
		Cues:   cues,
	}
}

// itoa keeps the cue text readable without pulling in a formatter.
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

func TestPagesCutsIntoTheRightNumberOfPages(t *testing.T) {
	cases := map[int]int{1: 13, 2: 7, 4: 4, 5: 3, 13: 1, 20: 1}
	one := sheetOf(13)
	for size, want := range cases {
		pages, err := split.Pages(one, size)
		if err != nil {
			t.Errorf("每页 %d 条分不了页：%v", size, err)
			continue
		}
		if len(pages) != want {
			t.Errorf("每页 %d 条分出 %d 页，想要 %d 页", size, len(pages), want)
		}
		if got, err := split.Count(one, size); err != nil || got != want {
			t.Errorf("每页 %d 条数出 %d 页/%v，想要 %d 页", size, got, err, want)
		}
	}
}

func TestPagesNumbersPagesFromOne(t *testing.T) {
	pages, err := split.Pages(sheetOf(13), 5)
	if err != nil {
		t.Fatalf("分不了页：%v", err)
	}
	for i, page := range pages {
		if page.No != i+1 {
			t.Errorf("第 %d 页的页码是 %d", i, page.No)
		}
	}
}

func TestPagesMarksEveryPageButTheLast(t *testing.T) {
	pages, err := split.Pages(sheetOf(13), 5)
	if err != nil {
		t.Fatalf("分不了页：%v", err)
	}
	for i, page := range pages {
		last := i == len(pages)-1
		if page.Marked() == last {
			t.Errorf("第 %d 页 marked=%v，最后一页=%v", page.No, page.Marked(), last)
		}
	}
	if pages[len(pages)-1].Marked() {
		t.Error("最后一页不该带续页标记")
	}
}

func TestPagesRefusesABadSize(t *testing.T) {
	one := sheetOf(5)
	for _, size := range []int{0, -1, -10} {
		if _, err := split.Pages(one, size); err == nil {
			t.Errorf("每页 %d 条应当被拒绝", size)
		} else if errs.CodeOf(err) != errs.CodeUsage {
			t.Errorf("每页 %d 条的失败码是 %s，想要 USAGE", size, errs.CodeOf(err))
		}
	}
	if _, err := split.Count(one, 0); err == nil {
		t.Error("数页数时也应当拒绝 0")
	}
}

func TestPagesRefusesAnEmptySheet(t *testing.T) {
	empty := sheetOf(0)
	_, err := split.Pages(empty, 5)
	if err == nil {
		t.Fatal("空稿应当分不了页")
	}
	if errs.CodeOf(err) != errs.CodeNotFound {
		t.Errorf("空稿的失败码是 %s，想要 NOT_FOUND", errs.CodeOf(err))
	}
}

func TestOf(t *testing.T) {
	one := sheetOf(13)
	page, err := split.Of(one, 5, 2)
	if err != nil {
		t.Fatalf("取第 2 页失败：%v", err)
	}
	if page.No != 2 || page.First() != 6 || page.Last() != 10 {
		t.Errorf("第 2 页是 %s", page.Line())
	}
	for _, no := range []int{0, -1, 4, 99} {
		if _, err := split.Of(one, 5, no); err == nil {
			t.Errorf("第 %d 页不该取得到", no)
		} else if errs.CodeOf(err) != errs.CodeNotFound {
			t.Errorf("取第 %d 页的失败码是 %s，想要 NOT_FOUND", no, errs.CodeOf(err))
		}
	}
}

func TestPageSpanAndLine(t *testing.T) {
	page, err := split.Of(sheetOf(13), 5, 3)
	if err != nil {
		t.Fatalf("取第 3 页失败：%v", err)
	}
	if got, want := page.Span(), "00:00:11,000 --> 00:00:13,800"; got != want {
		t.Errorf("跨度是 %q，想要 %q", got, want)
	}
	if got, want := page.Line(), "第 3 页 3 条 首条 11 末条 13 00:00:11,000 --> 00:00:13,800"; got != want {
		t.Errorf("印出来是 %q，想要 %q", got, want)
	}
}

func TestEmptyPageMethods(t *testing.T) {
	var page split.Page
	if page.Marked() {
		t.Error("空页不该带续页标记")
	}
	if len(page.Real()) != 0 {
		t.Error("空页不该有真字幕")
	}
	if page.First() != 0 || page.Last() != 0 {
		t.Errorf("空页的首末是 %d/%d", page.First(), page.Last())
	}
	if got, want := page.Span(), "00:00:00,000 --> 00:00:00,000"; got != want {
		t.Errorf("空页的跨度是 %q", got)
	}
}

func TestSheetsCarryThePageNumberInTheirName(t *testing.T) {
	parts, err := split.Sheets(sheetOf(13), 5)
	if err != nil {
		t.Fatalf("拆不出分页稿：%v", err)
	}
	want := []string{"s-p01", "s-p02", "s-p03"}
	if len(parts) != len(want) {
		t.Fatalf("拆出 %d 份，想要 %d 份", len(parts), len(want))
	}
	for i := range want {
		if parts[i].ID != want[i] {
			t.Errorf("第 %d 份的编号是 %q，想要 %q", i, parts[i].ID, want[i])
		}
		if !parts[i].Anchor.Equal(sheetOf(13).Anchor) {
			t.Errorf("第 %d 份的基准变了", i)
		}
	}
	if _, err := split.Sheets(sheetOf(13), 0); err == nil {
		t.Error("每页 0 条应当拆不出分页稿")
	}
}
