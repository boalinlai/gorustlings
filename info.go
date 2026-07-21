package main

// Exercise describes a single exercise for the runner.
type Exercise struct {
	// Name is the exercise's unique identifier, used on the command line
	// (e.g. "hint variables1").
	Name string
	// Dir is the exercise's package directory, relative to exercises/.
	Dir string
	// File is the student-editable source file within Dir. The runner
	// checks this file for the "I AM NOT DONE" marker.
	File string
	// Hint is shown when the student is stuck (via the "hint" command,
	// or automatically after repeated failures in watch mode).
	Hint string
	// Solution is a reference implementation, shown via the "solution"
	// command. It is never compiled.
	Solution string
}

var exercises = []Exercise{
	{
		Name: "hello",
		Dir:  "00_intro/hello",
		File: "hello.go",
		Hint: `Replace the placeholder string with exactly "Hello, gorustlings!".`,
		Solution: `func Greeting() string {
	return "Hello, gorustlings!"
}`,
	},
	{
		Name: "variables1",
		Dir:  "01_variables/variables1",
		File: "variables1.go",
		Hint: `Give x an initial value: "var x int = 5" or replace the two lines
with the short variable declaration "x := 5".`,
		Solution: `func XValue() int {
	x := 5
	return x
}`,
	},
	{
		Name: "types1",
		Dir:  "02_types/types1",
		File: "types1.go",
		Hint: `Go does not implicitly convert between numeric types. Convert count
to a float64 before dividing: float64(count).`,
		Solution: `func AverageOf(total float64, count int) float64 {
	return total / float64(count)
}`,
	},
	{
		Name: "functions1",
		Dir:  "03_functions/functions1",
		File: "functions1.go",
		Hint: `Return the sum of a and b instead of the hardcoded 0.`,
		Solution: `func Add(a int, b int) int {
	return a + b
}`,
	},
	{
		Name: "if1",
		Dir:  "04_control_flow/if1",
		File: "if1.go",
		Hint: `Check divisibility by 3 and 5 together first (n%15==0), then 3, then
5, then fall back to strconv.Itoa(n). Don't forget to import "strconv".`,
		Solution: `func FizzBuzz(n int) string {
	switch {
	case n%15 == 0:
		return "FizzBuzz"
	case n%3 == 0:
		return "Fizz"
	case n%5 == 0:
		return "Buzz"
	default:
		return strconv.Itoa(n)
	}
}`,
	},
	{
		Name: "slices1",
		Dir:  "05_slices/slices1",
		File: "slices1.go",
		Hint: `Loop over nums with "for _, n := range nums" and add each element to
total.`,
		Solution: `func Sum(nums []int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}`,
	},
	{
		Name: "maps1",
		Dir:  "06_maps/maps1",
		File: "maps1.go",
		Hint: `Create the map with make(map[string]int), then loop over words and
increment counts[word] for each one.`,
		Solution: `func WordCount(words []string) map[string]int {
	counts := make(map[string]int)
	for _, w := range words {
		counts[w]++
	}
	return counts
}`,
	},
	{
		Name: "structs1",
		Dir:  "07_structs/structs1",
		File: "structs1.go",
		Hint: `Add "Width float64" and "Height float64" fields to Rectangle, then
return r.Width * r.Height from Area.`,
		Solution: `type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}`,
	},
	{
		Name: "pointers1",
		Dir:  "08_pointers/pointers1",
		File: "pointers1.go",
		Hint: `Dereference the pointer to both read and write: *n = *n * 2.`,
		Solution: `func Double(n *int) {
	*n = *n * 2
}`,
	},
	{
		Name: "interfaces1",
		Dir:  "09_interfaces/interfaces1",
		File: "interfaces1.go",
		Hint: `Add a Perimeter method on Square (value receiver) that returns
4 * s.Side.`,
		Solution: `func (s Square) Perimeter() float64 {
	return 4 * s.Side
}`,
	},
	{
		Name: "errors1",
		Dir:  "10_errors/errors1",
		File: "errors1.go",
		Hint: `Check for b == 0 before dividing and return ErrDivideByZero (with a
zero result) in that case, instead of letting the division panic.`,
		Solution: `func Divide(a, b int) (int, error) {
	if b == 0 {
		return 0, ErrDivideByZero
	}
	return a / b, nil
}`,
	},
	{
		Name: "closures1",
		Dir:  "11_closures/closures1",
		File: "closures1.go",
		Hint: `Declare a "count := 0" variable outside the returned function, then
increment and return it inside the closure so each call sees the
previous value.`,
		Solution: `func Counter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}`,
	},
	{
		Name: "goroutines1",
		Dir:  "12_goroutines/goroutines1",
		File: "goroutines1.go",
		Hint: `Use a sync.WaitGroup: for each index i, wg.Add(1) and launch a
goroutine that writes nums[i]*nums[i] into results[i] then calls
wg.Done(). Call wg.Wait() before returning results.`,
		Solution: `func SquareAll(nums []int) []int {
	results := make([]int, len(nums))
	var wg sync.WaitGroup
	for i, n := range nums {
		wg.Add(1)
		go func(i, n int) {
			defer wg.Done()
			results[i] = n * n
		}(i, n)
	}
	wg.Wait()
	return results
}`,
	},
}
