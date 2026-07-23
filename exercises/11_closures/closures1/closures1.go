// Implement Counter so that it returns a function which, on each call,
// returns the next integer starting at 1 (1, 2, 3, ...). Each call to
// Counter() should start its own independent count.
package closures1

func Counter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}
