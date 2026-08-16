// Package tidy puts a cue sheet in order.
//
// Tidying never touches what a cue says, only where it sits and what number it
// carries: the cues are put in time order, cues that run into each other are
// pulled apart, cues that flash by too briefly or sit too long are brought inside
// the limits, neighbours that belong together are folded into one, and the whole
// sheet is renumbered from 1 at the end.
package tidy

import (
	"time"

	"zimu/internal/errs"
	"zimu/internal/model"
	"zimu/internal/rules"
	"zimu/internal/text"
)

// MinGap is the smallest space the tool leaves between two cues.
const MinGap = 120 * time.Millisecond

// Renumber gives the cues the numbers 1, 2, 3 in the order they sit.
func Renumber(cues []model.Cue) {
	for i := range cues {
		cues[i].Index = i + 1
	}
}

// Sort puts a sheet in time order and renumbers it.
func Sort(sheet model.Sheet) model.Sheet {
	out := sheet.Clone()
	model.SortCues(out.Cues)
	Renumber(out.Cues)
	return out
}

// Shift moves every cue on a sheet by the same stretch.
//
// A cue that would be pushed before the beginning of the programme starts at the
// beginning instead, and a cue whose whole span would land before the beginning
// keeps the length it had.
func Shift(sheet model.Sheet, by time.Duration) model.Sheet {
	out := sheet.Clone()
	for i := range out.Cues {
		hold := out.Cues[i].Hold()
		start := out.Cues[i].Start + by
		if start < 0 {
			start = 0
		}
		out.Cues[i].Start = start
		out.Cues[i].End = start + hold
	}
	return out
}

// Clamp brings every cue inside the hold limits and pulls apart cues that run into
// each other.
//
// The cues are walked in the order they sit, so a cue that has been pushed later
// is what the next cue is measured against.
func Clamp(sheet model.Sheet) model.Sheet {
	out := Sort(sheet)
	floor := time.Duration(rules.HoldFloorMS) * time.Millisecond
	ceil := time.Duration(rules.HoldCeilMS) * time.Millisecond
	var last time.Duration
	for i := range out.Cues {
		cue := &out.Cues[i]
		if cue.Start < last+MinGap && i > 0 {
			cue.Start = last + MinGap
		}
		hold := cue.Hold()
		switch {
		case hold < floor:
			hold = floor
		case hold > ceil:
			hold = ceil
		}
		cue.End = cue.Start + hold
		last = cue.End
	}
	Renumber(out.Cues)
	return out
}

// Fold folds neighbours that belong together into one cue.
//
// Two cues belong together when the second starts within the given space of the
// first ending, when they are said by the same person, and when the two of them
// together still fit inside the row and width limits. Folding is walked from the
// front and a folded cue can take in the one after it as well, so a run of short
// fragments comes back as one line.
func Fold(sheet model.Sheet, within time.Duration) model.Sheet {
	out := Sort(sheet)
	folded := make([]model.Cue, 0, len(out.Cues))
	for _, cue := range out.Cues {
		if len(folded) == 0 {
			folded = append(folded, cue.Clone())
			continue
		}
		head := &folded[len(folded)-1]
		if !joinable(*head, cue, within) {
			folded = append(folded, cue.Clone())
			continue
		}
		head.Lines = append(head.Lines, cue.Lines...)
		if cue.End > head.End {
			head.End = cue.End
		}
	}
	out.Cues = folded
	Renumber(out.Cues)
	return out
}

// joinable reports whether the second cue can be folded into the first.
func joinable(head, next model.Cue, within time.Duration) bool {
	if head.Speaker != next.Speaker {
		return false
	}
	if next.Start < head.End {
		return false
	}
	if next.Start-head.End > within {
		return false
	}
	rows := head.Rows() + next.Rows()
	if rows > rules.RowCount {
		return false
	}
	widest := head.Widest()
	if w := next.Widest(); w > widest {
		widest = w
	}
	return widest <= rules.LineCells
}

// Reflow breaks the lines of every cue so that no line is wider than the limit.
func Reflow(sheet model.Sheet) model.Sheet {
	out := sheet.Clone()
	for i := range out.Cues {
		lines := make([]string, 0, len(out.Cues[i].Lines))
		for _, line := range out.Cues[i].Lines {
			lines = append(lines, text.Wrap(line, rules.LineCells)...)
		}
		out.Cues[i].Lines = lines
	}
	return out
}

// All runs the whole tidy: order, fold, reflow, clamp, renumber.
func All(sheet model.Sheet) model.Sheet {
	return Clamp(Reflow(Fold(Sort(sheet), MinGap*4)))
}

// Gap is the space between two cues that sit next to each other.
type Gap struct {
	// Before is the number of the earlier cue.
	Before int
	// After is the number of the later cue.
	After int
	// Space is how long the screen is empty between them, negative where they
	// overlap.
	Space time.Duration
}

// Overlap reports whether the two cues are on screen at the same time.
func (g Gap) Overlap() bool {
	return g.Space < 0
}

// Gaps lists the space between every pair of cues that sit next to each other.
func Gaps(sheet model.Sheet) []Gap {
	ordered := Sort(sheet)
	out := make([]Gap, 0, len(ordered.Cues))
	for i := 1; i < len(ordered.Cues); i++ {
		out = append(out, Gap{
			Before: ordered.Cues[i-1].Index,
			After:  ordered.Cues[i].Index,
			Space:  ordered.Cues[i].Start - ordered.Cues[i-1].End,
		})
	}
	return out
}

// Overlaps keeps only the pairs that are on screen at the same time.
func Overlaps(sheet model.Sheet) []Gap {
	out := make([]Gap, 0, 4)
	for _, g := range Gaps(sheet) {
		if g.Overlap() {
			out = append(out, g)
		}
	}
	return out
}

// Longest is the cue that stays on screen longest, and how long it stays.
func Longest(sheet model.Sheet) (model.Cue, time.Duration) {
	var best model.Cue
	var most time.Duration
	for _, cue := range sheet.Cues {
		if hold := cue.Hold(); hold > most {
			most = hold
			best = cue
		}
	}
	return best, most
}

// Widest is the cue with the widest line, and how wide that line is.
func Widest(sheet model.Sheet) (model.Cue, int) {
	var best model.Cue
	widest := -1
	for _, cue := range sheet.Cues {
		if w := cue.Widest(); w > widest {
			widest = w
			best = cue
		}
	}
	if widest < 0 {
		widest = 0
	}
	return best, widest
}

// Join merges two sheets into one.
//
// Only sheets pinned to the same instant can be merged: every offset on a sheet is
// measured from that instant, so merging sheets pinned to two different moments
// would put cues on one time line that were never on one time line.
func Join(a, b model.Sheet) (model.Sheet, error) {
	if !model.SameAnchor(a, b) {
		return model.Sheet{}, errs.New(errs.CodeRule,
			"字幕稿 %s 与 %s 的基准时刻不同（%s / %s），不能合并",
			a.ID, b.ID, a.AnchorText(), b.AnchorText())
	}
	out := a.Clone()
	out.ID = a.ID + "+" + b.ID
	out.Title = a.Title + " / " + b.Title
	for _, cue := range b.Cues {
		out.Cues = append(out.Cues, cue.Clone())
	}
	return Sort(out), nil
}
