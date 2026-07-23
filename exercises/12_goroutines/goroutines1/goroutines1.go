// Implement SquareAll so that it computes the square of every number in
// nums concurrently (one goroutine per element) and returns the results
// in the same order as the input. Use a sync.WaitGroup to wait for all
// goroutines to finish before returning.
package goroutines1

import "sync"

func SquareAll(nums []int) []int {
	results := make([]int, len(nums))
	var wg sync.WaitGroup

	for i, num := range nums {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i] = num * num
		}()
	}

	wg.Wait()
	return results
}
