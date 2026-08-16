// Package check holds a cue sheet up against the rule set.
//
// One cue can be over the line on several rules at once, so what a caller gets
// back for that cue is one error that carries every one of them. Carrying several
// failures under one error is what the plural unwrap is for: it hands back the
// whole run of failures, and that is the only way the standard matching walks into
// all of them. Hand back a shorter run than the cue collected and every failure
// left out becomes unreachable - the printed sentence still names it, but no
// caller can match on it, and no board that counts by rule can find it.
package check

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"zimu/internal/errs"
	"zimu/internal/model"
	"zimu/internal/rules"
)

// Note is one rule one cue is over the line on.
type Note struct {
	// RuleID is the rule that fired.
	RuleID string
	// Name is what that rule is called.
	Name string
	// Limit is the number the rule compares against.
	Limit int
	// Unit is what the limit is counted in.
	Unit string
	// Got is what the rule measured on this cue.
	Got int
	// Err is this single break as a failure.
	Err error
}

// Line writes the note the way the boards print it.
func (n Note) Line() string {
	return fmt.Sprintf("%s %s 实测 %d %s 限值 %d", n.RuleID, n.Name, n.Got, n.Unit, n.Limit)
}

// Faults is every failure one cue collected, folded into one error.
type Faults struct {
	// Index is the cue's place on the sheet.
	Index int
	// List is every failure the cue collected, in rule order.
	List []error
}

// Error prints how many failures the cue collected and what they were.
func (f *Faults) Error() string {
	if f == nil || len(f.List) == 0 {
		return "第 0 条字幕没有问题"
	}
	parts := make([]string, 0, len(f.List))
	for _, one := range f.List {
		parts = append(parts, one.Error())
	}
	return fmt.Sprintf("第 %d 条字幕有 %d 处问题：%s",
		f.Index, len(f.List), strings.Join(parts, "；"))
}

// Unwrap hands back every failure the cue collected.
//
// All of them, not the first one: the plural unwrap is what lets the standard
// matching reach a failure that is not at the head of the run, and a caller asking
// about the third rule a cue broke has to get a straight answer.
func (f *Faults) Unwrap() []error {
	if f == nil || len(f.List) == 0 {
		return nil
	}
	out := make([]error, len(f.List))
	copy(out, f.List)
	return out
}

// Count is how many failures the cue collected.
func (f *Faults) Count() int {
	if f == nil {
		return 0
	}
	return len(f.List)
}

// Trouble is what one cue looks like once the rules have been over it.
type Trouble struct {
	// Index is the cue's place on the sheet.
	Index int
	// Notes is one entry per rule the cue is over the line on.
	Notes []Note
	// Err is every one of those breaks folded into one failure, nil for a clean
	// cue.
	Err error
}

// Clean reports whether the cue is over no line at all.
func (t Trouble) Clean() bool {
	return len(t.Notes) == 0
}

// RuleIDs lists the rules the cue is over the line on.
func (t Trouble) RuleIDs() []string {
	out := make([]string, 0, len(t.Notes))
	for _, n := range t.Notes {
		out = append(out, n.RuleID)
	}
	return out
}

// Cue looks one cue over.
func Cue(cue model.Cue) Trouble {
	out := Trouble{Index: cue.Index}
	list := make([]error, 0, 3)
	for _, rule := range rules.Set() {
		broken, got := rule.Broken(cue)
		if !broken {
			continue
		}
		note := Note{
			RuleID: rule.ID,
			Name:   rule.Name,
			Limit:  rule.Limit,
			Unit:   rule.Unit,
			Got:    got,
		}
		note.Err = errs.Wrap(errs.CodeRule, rule.Err,
			"第 %d 条字幕 %s：实测 %d %s，限值 %d",
			cue.Index, rule.Name, got, rule.Unit, rule.Limit)
		out.Notes = append(out.Notes, note)
		list = append(list, note.Err)
	}
	if len(list) > 0 {
		out.Err = &Faults{Index: cue.Index, List: list}
	}
	return out
}

// Sheet looks a whole sheet over, cue by cue, in the order the sheet holds them.
func Sheet(sheet model.Sheet) []Trouble {
	out := make([]Trouble, 0, len(sheet.Cues))
	for _, cue := range sheet.Cues {
		out = append(out, Cue(cue))
	}
	return out
}

// Dirty keeps only the cues that are over a line.
func Dirty(sheet model.Sheet) []Trouble {
	out := make([]Trouble, 0, 8)
	for _, one := range Sheet(sheet) {
		if !one.Clean() {
			out = append(out, one)
		}
	}
	return out
}

// Reachable lists the rules a failure can be matched against.
//
// This is the reader's side of the plural unwrap: it asks the standard matching
// about every rule in the set and keeps the ones that answer yes.
func Reachable(err error) []string {
	if err == nil {
		return nil
	}
	out := make([]string, 0, 4)
	for _, rule := range rules.Set() {
		if errors.Is(err, rule.Err) {
			out = append(out, rule.ID)
		}
	}
	return out
}

// Board counts the breaks on a sheet by rule.
type Board struct {
	// Counts is how many cues broke each rule.
	Counts map[string]int
	// Cues is how many cues are over at least one line.
	Cues int
	// Breaks is how many breaks there are in total.
	Breaks int
	// Worst is the cue with the most breaks, 0 where the sheet is clean.
	Worst int
	// WorstCount is how many breaks that cue collected.
	WorstCount int
}

// Tally counts the breaks on a sheet.
func Tally(sheet model.Sheet) Board {
	out := Board{Counts: map[string]int{}}
	for _, one := range Sheet(sheet) {
		if one.Clean() {
			continue
		}
		out.Cues++
		out.Breaks += len(one.Notes)
		for _, n := range one.Notes {
			out.Counts[n.RuleID]++
		}
		if len(one.Notes) > out.WorstCount {
			out.WorstCount = len(one.Notes)
			out.Worst = one.Index
		}
	}
	return out
}

// Lines lists the board, in the order the rule set holds the rules.
func (b Board) Lines() []string {
	out := make([]string, 0, len(b.Counts))
	for _, id := range rules.IDs() {
		if b.Counts[id] == 0 {
			continue
		}
		out = append(out, fmt.Sprintf("%s %d", id, b.Counts[id]))
	}
	return out
}

// ByCount lists the board with the most broken rule first, then by id.
func (b Board) ByCount() []string {
	ids := make([]string, 0, len(b.Counts))
	for id := range b.Counts {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		if b.Counts[ids[i]] != b.Counts[ids[j]] {
			return b.Counts[ids[i]] > b.Counts[ids[j]]
		}
		return ids[i] < ids[j]
	})
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, fmt.Sprintf("%s %d", id, b.Counts[id]))
	}
	return out
}

// Lint checks the tool against itself.
//
// Every rule a cue is reported as breaking has to be reachable through the folded
// failure that cue carries. Where the report and the failure disagree the tool is
// telling a caller something it cannot prove, and that is a mismatch rather than a
// rule break.
func Lint(sheet model.Sheet) error {
	for _, one := range Dirty(sheet) {
		want := one.RuleIDs()
		got := Reachable(one.Err)
		if same(want, got) {
			continue
		}
		return errs.New(errs.CodeMismatch,
			"第 %d 条字幕报告了 %s，但从合并后的失败里只能追到 %s",
			one.Index, join(want), join(got))
	}
	return nil
}

// same reports whether two runs of rule ids hold the same ids in the same order.
func same(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// join writes a run of rule ids for a sentence.
func join(ids []string) string {
	if len(ids) == 0 {
		return "（无）"
	}
	return strings.Join(ids, "+")
}

// Refuse turns a sheet's breaks into the failure a caller gets, or nil where the
// sheet is clean.
func Refuse(sheet model.Sheet) error {
	dirty := Dirty(sheet)
	if len(dirty) == 0 {
		return nil
	}
	board := Tally(sheet)
	return errs.Wrap(errs.CodeRule, dirty[0].Err,
		"字幕稿 %s 有 %d 条字幕共 %d 处不合规", sheet.ID, board.Cues, board.Breaks)
}
