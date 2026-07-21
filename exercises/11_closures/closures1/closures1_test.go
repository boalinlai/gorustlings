package closures1

import "testing"

func TestCounter(t *testing.T) {
	next := Counter()
	for i := 1; i <= 3; i++ {
		if got := next(); got != i {
			t.Fatalf("call %d: next() = %d, want %d", i, got, i)
		}
	}
}

func TestCounterIndependent(t *testing.T) {
	a := Counter()
	b := Counter()
	a()
	a()
	if got := b(); got != 1 {
		t.Fatalf("b() = %d, want 1 (independent from a)", got)
	}
}
