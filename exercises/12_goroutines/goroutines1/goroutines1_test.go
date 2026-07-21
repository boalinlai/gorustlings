package goroutines1

import (
	"reflect"
	"testing"
)

func TestSquareAll(t *testing.T) {
	got := SquareAll([]int{1, 2, 3, 4, 5})
	want := []int{1, 4, 9, 16, 25}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("SquareAll(...) = %v, want %v", got, want)
	}
}

func TestSquareAllEmpty(t *testing.T) {
	got := SquareAll(nil)
	if len(got) != 0 {
		t.Fatalf("SquareAll(nil) = %v, want empty slice", got)
	}
}
