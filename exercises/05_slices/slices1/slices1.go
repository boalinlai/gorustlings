// Implement Sum so that it returns the sum of all elements in nums.
package slices1

func Sum(nums []int) int {
	total := 0
	for _, num := range nums {
		total += num
	}
	return total
}
