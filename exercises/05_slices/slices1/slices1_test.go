package slices1

import "testing"

func TestSum(t *testing.T) {
	cases := []struct {
		nums []int
		want int
	}{
		{[]int{1, 2, 3}, 6},
		{[]int{}, 0},
		{[]int{-1, 1}, 0},
		{[]int{10}, 10},
	}
	for _, c := range cases {
		if got := Sum(c.nums); got != c.want {
			t.Errorf("Sum(%v) = %d, want %d", c.nums, got, c.want)
		}
	}
}
