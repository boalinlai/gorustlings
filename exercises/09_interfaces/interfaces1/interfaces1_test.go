package interfaces1

import "testing"

func TestSquarePerimeter(t *testing.T) {
	sq := Square{Side: 5}
	if got := sq.Perimeter(); got != 20 {
		t.Fatalf("Perimeter() = %v, want 20", got)
	}
}

func TestTotalPerimeter(t *testing.T) {
	shapes := []Shape{Square{Side: 2}, Square{Side: 3}}
	if got := TotalPerimeter(shapes); got != 20 {
		t.Fatalf("TotalPerimeter(...) = %v, want 20", got)
	}
}
