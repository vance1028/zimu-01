// Package rules is the set of rules a cue sheet is held to.
//
// The set is built the first time anything asks for it and then handed out as a
// copy, so that every board in the tool is judging against one set. Building it
// happens inside a once-only guard, which means the build itself must not ask for
// the set again: the guard is not re-entrant, so a build that goes back through the
// front door waits for a build that is already running on the same goroutine and
// waits for ever. Every rule that is put together out of other rules therefore
// takes its parts from the run of rules already in hand inside the build.
package rules

import (
	"errors"
	"sync"

	"zimu/internal/model"
)

// The ids the rules are known by.
const (
	// IDOrder is a cue whose end is not after its start.
	IDOrder = "R-ORDER"
	// IDShort is a cue that does not stay long enough to be read.
	IDShort = "R-SHORT"
	// IDLong is a cue that stays far longer than it needs to.
	IDLong = "R-LONG"
	// IDWide is a cue with a line wider than the screen holds.
	IDWide = "R-WIDE"
	// IDRows is a cue with more lines than the screen holds.
	IDRows = "R-ROWS"
	// IDFast is a cue that goes by faster than it can be read.
	IDFast = "R-FAST"
	// IDPile is a cue that is over the line on width and on speed at once.
	IDPile = "R-PILE"
)

// The failure each rule stands for. These are package level so that a caller can
// ask whether a cue broke a particular rule without building the rule set first.
var (
	ErrOrder = errors.New("时间倒挂")
	ErrShort = errors.New("停留过短")
	ErrLong  = errors.New("停留过长")
	ErrWide  = errors.New("单行过宽")
	ErrRows  = errors.New("行数过多")
	ErrFast  = errors.New("语速过快")
	ErrPile  = errors.New("宽度与语速同时超限")
)

// The limits the rules compare against.
const (
	// HoldFloorMS is the shortest a cue may stay on screen.
	HoldFloorMS = 800
	// HoldCeilMS is the longest a cue may stay on screen.
	HoldCeilMS = 7000
	// LineCells is the widest a single line may be, in cells.
	LineCells = 20
	// RowCount is the most lines a cue may put on screen.
	RowCount = 2
	// RateTenths is the fastest a cue may read, in tenths of a cell per second.
	RateTenths = 200
)

// Rule is one thing a cue has to satisfy.
type Rule struct {
	// ID is what the rule is known by.
	ID string
	// Name is what the rule is called.
	Name string
	// Limit is the number the rule compares against.
	Limit int
	// Unit is what the limit is counted in.
	Unit string
	// Err is the failure this rule stands for.
	Err error
	// Parts are the ids of the rules this rule is put together out of, empty for
	// a rule that stands on its own.
	Parts []string
	// judge answers whether a cue is over the line, and by what measurement.
	judge func(model.Cue) (bool, int)
}

// Broken reports whether a cue is over this rule's line, and hands back the
// measurement the rule took.
func (r Rule) Broken(cue model.Cue) (bool, int) {
	if r.judge == nil {
		return false, 0
	}
	return r.judge(cue)
}

// Compound reports whether the rule is put together out of other rules.
func (r Rule) Compound() bool {
	return len(r.Parts) > 0
}

var (
	// once guards the one build of the set.
	once sync.Once
	// built is the set, once it has been built.
	built []Rule
)

// Set hands back the rule set, building it the first time it is asked for.
//
// The caller gets a copy, so nothing it does to the run it holds can reach the
// set everything else is judging against.
func Set() []Rule {
	once.Do(func() { built = assemble() })
	out := make([]Rule, len(built))
	copy(out, built)
	return out
}

// assemble builds the whole set.
//
// The rules that stand on their own are built first, and the rule that is put
// together out of two of them takes its parts from that run - the run already in
// hand here - rather than by asking for the set again. Asking for the set from
// inside the build would come back to the once-only guard that is running this
// very function and stop there for good.
func assemble() []Rule {
	basic := basics()
	return append(basic, pile(pick(basic, IDWide, IDFast)))
}

// basics builds the rules that stand on their own.
func basics() []Rule {
	return []Rule{
		{
			ID: IDOrder, Name: "时间倒挂", Limit: 0, Unit: "毫秒", Err: ErrOrder,
			judge: func(cue model.Cue) (bool, int) {
				gap := cue.End.Milliseconds() - cue.Start.Milliseconds()
				return gap <= 0, int(gap)
			},
		},
		{
			ID: IDShort, Name: "停留过短", Limit: HoldFloorMS, Unit: "毫秒", Err: ErrShort,
			judge: func(cue model.Cue) (bool, int) {
				hold := int(cue.Hold().Milliseconds())
				if hold <= 0 {
					return false, hold
				}
				return hold < HoldFloorMS, hold
			},
		},
		{
			ID: IDLong, Name: "停留过长", Limit: HoldCeilMS, Unit: "毫秒", Err: ErrLong,
			judge: func(cue model.Cue) (bool, int) {
				hold := int(cue.Hold().Milliseconds())
				return hold > HoldCeilMS, hold
			},
		},
		{
			ID: IDWide, Name: "单行过宽", Limit: LineCells, Unit: "格", Err: ErrWide,
			judge: func(cue model.Cue) (bool, int) {
				widest := cue.Widest()
				return widest > LineCells, widest
			},
		},
		{
			ID: IDRows, Name: "行数过多", Limit: RowCount, Unit: "行", Err: ErrRows,
			judge: func(cue model.Cue) (bool, int) {
				rows := cue.Rows()
				return rows > RowCount, rows
			},
		},
		{
			ID: IDFast, Name: "语速过快", Limit: RateTenths, Unit: "格每秒的十分之一", Err: ErrFast,
			judge: func(cue model.Cue) (bool, int) {
				rate := cue.Rate()
				if rate == 0 {
					return false, 0
				}
				return rate > RateTenths, rate
			},
		},
	}
}

// pick finds the named rules inside a run of rules already in hand, keeping the
// order the ids were asked for.
func pick(from []Rule, ids ...string) []Rule {
	out := make([]Rule, 0, len(ids))
	for _, id := range ids {
		for _, one := range from {
			if one.ID == id {
				out = append(out, one)
				break
			}
		}
	}
	return out
}

// pile builds the rule that fires when every one of its parts fires.
func pile(parts []Rule) Rule {
	names := make([]string, 0, len(parts))
	for _, one := range parts {
		names = append(names, one.ID)
	}
	kept := make([]Rule, len(parts))
	copy(kept, parts)
	return Rule{
		ID: IDPile, Name: "宽度与语速同时超限", Limit: len(kept), Unit: "条", Err: ErrPile,
		Parts: names,
		judge: func(cue model.Cue) (bool, int) {
			if len(kept) == 0 {
				return false, 0
			}
			hit := 0
			for _, one := range kept {
				broken, _ := one.Broken(cue)
				if broken {
					hit++
				}
			}
			return hit == len(kept), hit
		},
	}
}

// Named finds one rule in the set by id.
func Named(id string) (Rule, bool) {
	for _, one := range Set() {
		if one.ID == id {
			return one, true
		}
	}
	return Rule{}, false
}

// IDs lists the ids of every rule in the set, in the order the set holds them.
func IDs() []string {
	set := Set()
	out := make([]string, 0, len(set))
	for _, one := range set {
		out = append(out, one.ID)
	}
	return out
}

// Count is how many rules the set holds.
func Count() int {
	return len(Set())
}

// Sentinel hands back the failure a rule id stands for.
func Sentinel(id string) (error, bool) {
	one, ok := Named(id)
	if !ok {
		return nil, false
	}
	return one.Err, true
}
