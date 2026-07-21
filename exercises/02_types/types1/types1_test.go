package types1

import "testing"

func TestAverageOf(t *testing.T) {
	got := AverageOf(10, 4)
	want := 2.5
	if got != want {
		t.Fatalf("AverageOf(10, 4) = %v, want %v", got, want)
	}
}
