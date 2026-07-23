// Implement Double so that it doubles the value stored at n's address
// in place (the caller should see the change through their own
// pointer). n is already a *int -- you need to dereference it to read
// and write the underlying value.
package pointers1

func Double(n *int) {
	if n == nil {
		return // Prevents a panic if a nil pointer is passed
	}
	*n = *n * 2 // Or simply: *n *= 2
}
