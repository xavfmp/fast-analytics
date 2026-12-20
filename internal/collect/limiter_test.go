package collect

import (
	"testing"
	"time"
)

func TestLimiterBurstThenRefuse(t *testing.T) {
	now := time.Unix(1000, 0)
	l := NewLimiter(1, 3)
	l.now = func() time.Time { return now }
	for i := 0; i < 3; i++ {
		if !l.Allow("a") {
			t.Fatalf("call %d refused", i)
		}
	}
	if l.Allow("a") {
		t.Fatal("4th call allowed")
	}
	if !l.Allow("b") {
		t.Fatal("other key must be independent")
	}
	now = now.Add(1100 * time.Millisecond)
	if !l.Allow("a") {
		t.Fatal("token not refilled")
	}
}

func TestLimiterForgetsIdleKeys(t *testing.T) {
	now := time.Unix(1000, 0)
	l := NewLimiter(1, 1)
	l.now = func() time.Time { return now }
	for i := 0; i < 20000; i++ {
		l.Allow(string(rune(i)) + "x")
	}
	now = now.Add(10 * time.Minute)
	l.Allow("fresh")
	if n := l.size(); n > 10 {
		t.Fatalf("%d keys retained", n)
	}
}
