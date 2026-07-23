// Define a Rectangle struct with Width and Height float64 fields, and
// implement the Area method on it (value receiver).
package structs1

type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}
