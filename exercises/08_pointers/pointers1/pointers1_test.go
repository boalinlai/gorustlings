package pointers1

import "testing"

func TestDouble(t *testing.T) {
	n := 21
	Double(&n)
	if n != 42 {
		t.Fatalf("after Double(&n), n = %d, want 42", n)
	}
}
