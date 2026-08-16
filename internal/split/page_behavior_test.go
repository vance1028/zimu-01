package split_test

import (
	"testing"

	"zimu/internal/split"
)

// TestPageKeepsEveryCueOnExactlyOnePage is the point of this file. The pages all sit
// on the sheet's own run of cues, and every page but the last has a marker put on it
// afterwards, so a page cut with room to grow would write its marker over the first
// cue of the page that follows. Walking every page size from 1 upwards is what
// catches that: at size 1 every page but the last loses its only cue, and at larger
// sizes it is the first cue of each following page that goes missing.
func TestPageKeepsEveryCueOnExactlyOnePage(t *testing.T) {
	const cues = 13
	one := sheetOf(cues)
	for size := 1; size <= cues+2; size++ {
		pages, err := split.Pages(one, size)
		if err != nil {
			t.Errorf("每页 %d 条分不了页：%v", size, err)
			continue
		}
		seen := map[int]int{}
		for _, page := range pages {
			for _, cue := range page.Real() {
				seen[cue.Index]++
			}
		}
		for index := 1; index <= cues; index++ {
			switch seen[index] {
			case 1:
			case 0:
				t.Errorf("每页 %d 条时第 %d 条一页也没落上", size, index)
			default:
				t.Errorf("每页 %d 条时第 %d 条落在了 %d 页上", size, index, seen[index])
			}
		}
	}
}

// TestPageFirstCueOfEveryPageIsTheRightCue pins down which cue each page starts on.
func TestPageFirstCueOfEveryPageIsTheRightCue(t *testing.T) {
	const cues = 13
	one := sheetOf(cues)
	for size := 1; size <= cues; size++ {
		pages, err := split.Pages(one, size)
		if err != nil {
			t.Errorf("每页 %d 条分不了页：%v", size, err)
			continue
		}
		for i, page := range pages {
			wantFirst := i*size + 1
			wantLast := wantFirst + size - 1
			if wantLast > cues {
				wantLast = cues
			}
			if page.First() != wantFirst {
				t.Errorf("每页 %d 条时第 %d 页的首条是 %d，想要 %d",
					size, page.No, page.First(), wantFirst)
			}
			if page.Last() != wantLast {
				t.Errorf("每页 %d 条时第 %d 页的末条是 %d，想要 %d",
					size, page.No, page.Last(), wantLast)
			}
			if got := len(page.Real()); got != wantLast-wantFirst+1 {
				t.Errorf("每页 %d 条时第 %d 页有 %d 条真字幕，想要 %d 条",
					size, page.No, got, wantLast-wantFirst+1)
			}
		}
	}
}

// TestPageCoversTheWholeSheet is the same statement counted from the other end: the
// pages together have to hold as many cues as the sheet does.
func TestPageCoversTheWholeSheet(t *testing.T) {
	for _, cues := range []int{1, 2, 5, 12, 13, 20} {
		one := sheetOf(cues)
		for size := 1; size <= cues+1; size++ {
			got, err := split.Cover(one, size)
			if err != nil {
				t.Errorf("%d 条按每页 %d 条数不出覆盖：%v", cues, size, err)
				continue
			}
			if got != cues {
				t.Errorf("%d 条按每页 %d 条只覆盖了 %d 条", cues, size, got)
			}
		}
	}
}

// TestPageLeavesTheSheetAlone is the plainest way to state it: cutting a sheet up is
// a read of the sheet, so the sheet itself must come out of it untouched.
func TestPageLeavesTheSheetAlone(t *testing.T) {
	const cues = 13
	one := sheetOf(cues)
	before := make([]int, 0, cues)
	beforeText := make([]string, 0, cues)
	for _, cue := range one.Cues {
		before = append(before, cue.Index)
		beforeText = append(beforeText, cue.Text())
	}

	for size := 1; size <= cues+2; size++ {
		if _, err := split.Pages(one, size); err != nil {
			t.Fatalf("每页 %d 条分不了页：%v", size, err)
		}
		if len(one.Cues) != cues {
			t.Fatalf("每页 %d 条分完之后稿上有 %d 条，本来是 %d 条", size, len(one.Cues), cues)
		}
		for i, cue := range one.Cues {
			if cue.Index != before[i] {
				t.Errorf("每页 %d 条分完之后稿上第 %d 位的序号变成了 %d，本来是 %d",
					size, i, cue.Index, before[i])
			}
			if cue.Text() != beforeText[i] {
				t.Errorf("每页 %d 条分完之后稿上第 %d 位的正文变成了 %q，本来是 %q",
					size, i, cue.Text(), beforeText[i])
			}
		}
	}
}

// TestPageMarkerSitsOnlyAtTheEndOfAPage checks that the marker went where it belongs
// rather than into somebody else's place: exactly one marker per page, at the end,
// and none at all on the last page.
func TestPageMarkerSitsOnlyAtTheEndOfAPage(t *testing.T) {
	const cues = 13
	one := sheetOf(cues)
	for size := 1; size <= cues; size++ {
		pages, err := split.Pages(one, size)
		if err != nil {
			t.Fatalf("每页 %d 条分不了页：%v", size, err)
		}
		for i, page := range pages {
			last := i == len(pages)-1
			marks := 0
			for at, cue := range page.Cues {
				if cue.Index != split.MarkIndex {
					continue
				}
				marks++
				if at != len(page.Cues)-1 {
					t.Errorf("每页 %d 条时第 %d 页的续页标记落在第 %d 位，不在页尾",
						size, page.No, at)
				}
			}
			want := 1
			if last {
				want = 0
			}
			if marks != want {
				t.Errorf("每页 %d 条时第 %d 页有 %d 个续页标记，想要 %d 个",
					size, page.No, marks, want)
			}
		}
	}
}

// TestPageMarkerPointsAtTheNextPage checks the text on the marker, which is the only
// thing on it a reader looks at.
func TestPageMarkerPointsAtTheNextPage(t *testing.T) {
	pages, err := split.Pages(sheetOf(13), 5)
	if err != nil {
		t.Fatalf("分不了页：%v", err)
	}
	want := []string{"（转第 2 页）", "（转第 3 页）"}
	for i, text := range want {
		page := pages[i]
		if !page.Marked() {
			t.Fatalf("第 %d 页应当带续页标记", page.No)
		}
		mark := page.Cues[len(page.Cues)-1]
		if got := mark.Text(); got != text {
			t.Errorf("第 %d 页的续页标记写着 %q，想要 %q", page.No, got, text)
		}
		if mark.Hold() != split.MarkHold {
			t.Errorf("第 %d 页的续页标记停留 %v，想要 %v", page.No, mark.Hold(), split.MarkHold)
		}
	}
}

// TestPageSheetsCarryTheSameCuesAsTheirPage checks the sheets handed to the writer,
// because that is the path a lost cue would leave the tool by.
func TestPageSheetsCarryTheSameCuesAsTheirPage(t *testing.T) {
	const cues = 13
	one := sheetOf(cues)
	for size := 1; size <= cues; size++ {
		pages, err := split.Pages(one, size)
		if err != nil {
			t.Fatalf("每页 %d 条分不了页：%v", size, err)
		}
		parts, err := split.Sheets(one, size)
		if err != nil {
			t.Fatalf("每页 %d 条拆不出分页稿：%v", size, err)
		}
		if len(parts) != len(pages) {
			t.Fatalf("每页 %d 条拆出 %d 份，分出 %d 页", size, len(parts), len(pages))
		}
		total := 0
		for i := range parts {
			if len(parts[i].Cues) != len(pages[i].Cues) {
				t.Errorf("每页 %d 条时第 %d 份有 %d 条，页上有 %d 条",
					size, i+1, len(parts[i].Cues), len(pages[i].Cues))
			}
			for _, cue := range parts[i].Cues {
				if cue.Index != split.MarkIndex {
					total++
				}
			}
		}
		if total != cues {
			t.Errorf("每页 %d 条时分页稿一共带了 %d 条真字幕，想要 %d 条", size, total, cues)
		}
	}
}
