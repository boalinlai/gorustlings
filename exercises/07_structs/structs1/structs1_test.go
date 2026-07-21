package structs1

import "testing"

func TestRectangleArea(t *testing.T) {
	r := Rectangle{Width: 3, Height: 4}
	if got := r.Area(); got != 12 {
		t.Fatalf("Area() = %v, want 12", got)
	}
}
