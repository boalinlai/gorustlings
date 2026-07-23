// Shape is an interface requiring a Perimeter method. Make Square
// implement it -- a square's perimeter is 4 times its side length.
package interfaces1

type Shape interface {
	Perimeter() float64
}

type Square struct {
	Side float64
}

// TODO: implement Perimeter on Square so it satisfies the Shape interface.
func (s Square) Perimeter() float64 {
	return 4 * s.Side
}
func TotalPerimeter(shapes []Shape) float64 {
	total := 0.0
	for _, s := range shapes {
		total += s.Perimeter()
	}
	return total
}
