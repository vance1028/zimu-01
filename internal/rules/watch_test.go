package rules_test

import (
	"testing"
	"time"
)

// Wait is how long a test in this package is willing to wait for the rule set.
const Wait = 2 * time.Second

// stuck remembers that the set has already failed to turn up once, so the rest of
// the package fails straight away instead of waiting all over again. Tests in one
// package run one after another, so a plain variable is enough.
var stuck bool

// took runs fn on another goroutine and hands back what it produced.
//
// Getting the rule set can only be slow in one way: the set is built once behind a
// guard, so if the build cannot finish, everything that asks for the set waits for
// ever. Waiting for ever in a test reports nothing at all, so every test in this
// package that touches the set goes through here and a set that does not turn up in
// time is reported as exactly that.
func took[T any](t *testing.T, what string, fn func() T) T {
	t.Helper()
	var zero T
	if stuck {
		t.Fatalf("规则集此前已经卡住，%s 不再等待", what)
		return zero
	}
	done := make(chan T, 1)
	go func() { done <- fn() }()
	select {
	case got := <-done:
		return got
	case <-time.After(Wait):
		stuck = true
		t.Fatalf("%s 等了 %v 还没拿到规则集：取用规则集的过程卡住了，不是慢", what, Wait)
		return zero
	}
}
