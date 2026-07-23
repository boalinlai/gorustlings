// Implement Divide so that it returns a/b, or ErrDivideByZero if b is 0.
// Callers should be able to detect that specific failure with
// errors.Is(err, ErrDivideByZero).
package errors1

import "errors"

var ErrDivideByZero = errors.New("divide by zero")

func Divide(a, b int) (int, error) {
	if b == 0 {
		return 0, ErrDivideByZero
	}
	return a / b, nil
}
