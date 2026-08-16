// Package model is the cue sheet itself: the cues, the sheet that holds them, and
// the instant the sheet is pinned to.
//
// Every offset on a sheet is measured from that instant, which is the moment the
// programme starts, and different houses write the same moment in their own zone -
// a Beijing cut writes 20:00 +08:00 and the archive copy of the same broadcast
// writes 12:00 UTC. Those are one instant, so the tool has to treat them as one:
// two instants are compared by asking whether they name the same moment, never by
// comparing the two values as they stand. A wall clock reading, a monotonic
// reading and a location all sit inside such a value, so two values naming one
// moment are routinely unequal as values, and comparing them that way would split
// one programme into two.
package model

import (
	"sort"
	"strings"
	"time"

	"zimu/internal/text"
)

// Cue is one subtitle: where it comes up, where it goes away, and what it says.
type Cue struct {
	// Index is the cue's place on the sheet, counted from 1.
	Index int
	// Start is when the cue comes up, measured from the sheet's anchor.
	Start time.Duration
	// End is when the cue goes away.
	End time.Duration
	// Lines is what the cue says, one entry per line on screen.
	Lines []string
	// Speaker is who is talking, or "" where the sheet does not say.
	Speaker string
}

// Hold is how long the cue stays on screen.
//
// A cue whose end is not after its start holds for nothing rather than for a
// negative stretch, so that every board can add holds up without checking signs.
func (c Cue) Hold() time.Duration {
	if c.End <= c.Start {
		return 0
	}
	return c.End - c.Start
}

// Rows is how many lines the cue puts on screen.
func (c Cue) Rows() int {
	n := 0
	for _, line := range c.Lines {
		if !text.Blank(line) {
			n++
		}
	}
	return n
}

// Widest is the widest line of the cue, in cells.
func (c Cue) Widest() int {
	return text.WidestOf(c.Lines)
}

// Cells is how much room the whole cue takes, in cells.
func (c Cue) Cells() int {
	return text.CellsOf(c.Lines)
}

// Text joins the cue's lines with a single space, markup dropped.
func (c Cue) Text() string {
	parts := make([]string, 0, len(c.Lines))
	for _, line := range c.Lines {
		bare := strings.TrimSpace(text.Bare(line))
		if bare != "" {
			parts = append(parts, bare)
		}
	}
	return strings.Join(parts, " ")
}

// Rate is how fast the cue reads, in cells per second, times ten.
//
// The rate is carried as tenths of a cell per second rather than as a fraction so
// that every board prints the same number on every machine.
func (c Cue) Rate() int {
	hold := c.Hold()
	if hold <= 0 {
		return 0
	}
	return int((int64(c.Cells()) * 10000) / hold.Milliseconds())
}

// Clone copies the cue, its lines included.
func (c Cue) Clone() Cue {
	out := c
	out.Lines = make([]string, len(c.Lines))
	copy(out.Lines, c.Lines)
	return out
}

// Sheet is a whole cue sheet.
type Sheet struct {
	// ID is the short name the command line uses.
	ID string
	// Title is what the sheet is called.
	Title string
	// Lang is the language the sheet is written in.
	Lang string
	// Anchor is the instant the programme starts, which every offset is measured
	// from.
	Anchor time.Time
	// Cues is the sheet's cues, in the order the sheet holds them.
	Cues []Cue
}

// Len is how many cues the sheet holds.
func (s Sheet) Len() int {
	return len(s.Cues)
}

// Clone copies the sheet and every cue on it.
func (s Sheet) Clone() Sheet {
	out := s
	out.Cues = make([]Cue, 0, len(s.Cues))
	for _, c := range s.Cues {
		out.Cues = append(out.Cues, c.Clone())
	}
	return out
}

// Runtime is where the last cue on the sheet goes away.
func (s Sheet) Runtime() time.Duration {
	var last time.Duration
	for _, c := range s.Cues {
		if c.End > last {
			last = c.End
		}
	}
	return last
}

// Hold is how long the sheet keeps something on screen in total.
func (s Sheet) Hold() time.Duration {
	var total time.Duration
	for _, c := range s.Cues {
		total += c.Hold()
	}
	return total
}

// Find looks a cue up by its place on the sheet.
func (s Sheet) Find(index int) (Cue, bool) {
	for _, c := range s.Cues {
		if c.Index == index {
			return c, true
		}
	}
	return Cue{}, false
}

// AnchorText writes the sheet's anchor the way the boards print it, in the zone
// the sheet was written in.
func (s Sheet) AnchorText() string {
	return s.Anchor.Format("2006-01-02 15:04:05 -07:00")
}

// SameAnchor reports whether two sheets are pinned to the same instant.
//
// The two values are asked whether they name the same moment. They are not
// compared as values: the same moment written in Beijing and written in UTC is two
// different values holding two different wall readings and two different
// locations, and comparing the values would call one programme two.
func SameAnchor(a, b Sheet) bool {
	return a.Anchor.Equal(b.Anchor)
}

// AnchorGroups numbers the sheets by the instant they are pinned to.
//
// Sheets pinned to one moment get one number, counted from 1 in the order the
// moments first turn up, so that a caller can see at a glance which sheets belong
// to the same programme.
func AnchorGroups(sheets []Sheet) []int {
	seen := make([]Sheet, 0, len(sheets))
	out := make([]int, len(sheets))
	for i, sheet := range sheets {
		group := 0
		for j, one := range seen {
			if SameAnchor(one, sheet) {
				group = j + 1
				break
			}
		}
		if group == 0 {
			seen = append(seen, sheet)
			group = len(seen)
		}
		out[i] = group
	}
	return out
}

// CountGroups is how many distinct instants a run of sheets is pinned to.
func CountGroups(sheets []Sheet) int {
	most := 0
	for _, g := range AnchorGroups(sheets) {
		if g > most {
			most = g
		}
	}
	return most
}

// SortCues puts the cues in the order the sheet should hold them: earliest start
// first, then the shorter cue first, then by the place already on the cue.
func SortCues(cues []Cue) {
	sort.SliceStable(cues, func(i, j int) bool {
		if cues[i].Start != cues[j].Start {
			return cues[i].Start < cues[j].Start
		}
		if cues[i].End != cues[j].End {
			return cues[i].End < cues[j].End
		}
		return cues[i].Index < cues[j].Index
	})
}
