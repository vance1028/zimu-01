// Package split cuts a cue sheet into pages.
//
// A page is a run of cues taken out of the sheet, and every page but the last one
// is closed with a carry-on marker so that a reader knows the sheet goes on. The
// marker is put on afterwards, which is what makes the way a page is cut matter: a
// page cut so that it can still grow into what follows it would write its marker
// over the first cue of the next page, because the pages all sit on the sheet's own
// run of cues. Each page is therefore cut with its room held down to exactly the
// cues it holds, so that adding the marker has to take room of its own and the next
// page is left alone.
package split

import (
	"fmt"
	"time"

	"zimu/internal/errs"
	"zimu/internal/model"
	"zimu/internal/tc"
)

// MarkIndex is the number a carry-on marker carries. A cue on a sheet is numbered
// from 1, so nothing real ever carries it.
const MarkIndex = 0

// MarkHold is how long a carry-on marker would stay on screen.
const MarkHold = 400 * time.Millisecond

// Page is one page of a sheet.
type Page struct {
	// No is the page number, counted from 1.
	No int
	// Cues is what the page holds, the carry-on marker included where there is
	// one.
	Cues []model.Cue
}

// Marked reports whether the page is closed with a carry-on marker.
func (p Page) Marked() bool {
	if len(p.Cues) == 0 {
		return false
	}
	return p.Cues[len(p.Cues)-1].Index == MarkIndex
}

// Real is what the page holds of the sheet itself, which is everything on it that
// is not a carry-on marker.
func (p Page) Real() []model.Cue {
	out := make([]model.Cue, 0, len(p.Cues))
	for _, cue := range p.Cues {
		if cue.Index == MarkIndex {
			continue
		}
		out = append(out, cue)
	}
	return out
}

// First is the number of the first real cue on the page, 0 for an empty page.
func (p Page) First() int {
	real := p.Real()
	if len(real) == 0 {
		return 0
	}
	return real[0].Index
}

// Last is the number of the last real cue on the page, 0 for an empty page.
func (p Page) Last() int {
	real := p.Real()
	if len(real) == 0 {
		return 0
	}
	return real[len(real)-1].Index
}

// Span writes where the page begins and where it ends.
func (p Page) Span() string {
	if len(p.Cues) == 0 {
		return tc.Span(0, 0)
	}
	return tc.Span(p.Cues[0].Start, p.Cues[len(p.Cues)-1].End)
}

// Line writes the page the way the boards print it.
func (p Page) Line() string {
	return fmt.Sprintf("第 %d 页 %d 条 首条 %d 末条 %d %s",
		p.No, len(p.Real()), p.First(), p.Last(), p.Span())
}

// Pages cuts a sheet into pages of at most size cues each.
//
// Every page but the last is closed with a carry-on marker. Each page is cut with
// its room held down to the cues it holds, so that putting the marker on takes room
// of its own rather than writing over the first cue of the page that follows.
func Pages(sheet model.Sheet, size int) ([]Page, error) {
	if size < 1 {
		return nil, errs.New(errs.CodeUsage, "每页条数 %d 不是正数", size)
	}
	cues := sheet.Cues
	if len(cues) == 0 {
		return nil, errs.New(errs.CodeNotFound, "字幕稿 %s 一条字幕也没有", sheet.ID)
	}
	pages := make([]Page, 0, (len(cues)+size-1)/size)
	for at := 0; at < len(cues); at += size {
		end := at + size
		if end > len(cues) {
			end = len(cues)
		}
		pages = append(pages, Page{No: len(pages) + 1, Cues: cues[at:end:end]})
	}
	for i := 0; i < len(pages)-1; i++ {
		pages[i].Cues = append(pages[i].Cues, mark(pages[i], pages[i+1]))
	}
	return pages, nil
}

// mark builds the carry-on marker that closes a page.
func mark(page, next Page) model.Cue {
	last := page.Cues[len(page.Cues)-1]
	return model.Cue{
		Index: MarkIndex,
		Start: last.End,
		End:   last.End + MarkHold,
		Lines: []string{fmt.Sprintf("（转第 %d 页）", next.No)},
	}
}

// Count is how many pages a sheet cuts into.
func Count(sheet model.Sheet, size int) (int, error) {
	if size < 1 {
		return 0, errs.New(errs.CodeUsage, "每页条数 %d 不是正数", size)
	}
	return (len(sheet.Cues) + size - 1) / size, nil
}

// Of hands back one page by number.
func Of(sheet model.Sheet, size, no int) (Page, error) {
	pages, err := Pages(sheet, size)
	if err != nil {
		return Page{}, err
	}
	if no < 1 || no > len(pages) {
		return Page{}, errs.New(errs.CodeNotFound,
			"字幕稿 %s 按每页 %d 条只有 %d 页，没有第 %d 页", sheet.ID, size, len(pages), no)
	}
	return pages[no-1], nil
}

// Sheets turns every page into a sheet of its own, which is what the writer takes.
func Sheets(sheet model.Sheet, size int) ([]model.Sheet, error) {
	pages, err := Pages(sheet, size)
	if err != nil {
		return nil, err
	}
	out := make([]model.Sheet, 0, len(pages))
	for _, page := range pages {
		one := sheet
		one.ID = fmt.Sprintf("%s-p%02d", sheet.ID, page.No)
		one.Title = fmt.Sprintf("%s（第 %d 页）", sheet.Title, page.No)
		one.Cues = page.Cues
		out = append(out, one)
	}
	return out, nil
}

// Cover reports whether every real cue on the sheet turns up on exactly one page,
// which is what a caller checks after cutting a sheet up.
func Cover(sheet model.Sheet, size int) (int, error) {
	pages, err := Pages(sheet, size)
	if err != nil {
		return 0, err
	}
	seen := 0
	for _, page := range pages {
		seen += len(page.Real())
	}
	return seen, nil
}
