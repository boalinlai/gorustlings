// Implement FizzBuzz for a single number n:
//   - if n is divisible by 3 and 5, return "FizzBuzz"
//   - if n is divisible by 3 only, return "Fizz"
//   - if n is divisible by 5 only, return "Buzz"
//   - otherwise, return the number as a string (use strconv.Itoa)
package if1

import "strconv"

func FizzBuzz(n int) string {
	switch {
	case n%3 == 0 && n%5 == 0:
		return "FizzBuzz"
	case n%3 == 0:
		return "Fizz"
	case n%5 == 0:
		return "Buzz"
	default:
		return strconv.Itoa(n)
	}
}
