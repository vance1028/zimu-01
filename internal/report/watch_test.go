package report_test

import (
	"testing"
	"time"
)

// Wait is how long a test in this package is willing to wait for a board.
const Wait = 2 * time.Second

// stuck remembers that a board has already failed to come back once, so the rest of
// the package fails straight away instead of waiting all over again.
var stuck bool

// board runs fn on another goroutine and hands back the board it produced.
//
// Every board here reaches for the rule set, which is built once behind a guard, so a
// build that cannot finish holds every board in the package for ever. A test that
// waits for ever reports nothing, so every board goes through here.
func board[T any](t *testing.T, what string, fn func() T) T {
	t.Helper()
	var zero T
	if stuck {
		t.Fatalf("此前已经卡住过，%s 不再等待", what)
		return zero
	}
	done := make(chan T, 1)
	go func() { done <- fn() }()
	select {
	case got := <-done:
		return got
	case <-time.After(Wait):
		stuck = true
		t.Fatalf("%s 等了 %v 还没回来：卡住了，不是慢", what, Wait)
		return zero
	}
}
