// I AM NOT DONE

// Go requires explicit conversion between numeric types -- there is no
// implicit widening or narrowing like in some other languages.
// Fix the conversion below so it compiles: convert `count` (an int)
// to a float64 before dividing.
package types1

func AverageOf(total float64, count int) float64 {
	return total / count
}
