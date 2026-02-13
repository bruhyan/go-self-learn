package structs

import "math"

type Rectangle struct {
	Width  float64
	Height float64
}

func (rect *Rectangle) Perimeter() float64 {
	return (2 * rect.Width) + (2 * rect.Height)
}

func (rect *Rectangle) Area() float64 {
	return rect.Width * rect.Height
}

type Circle struct {
	radius float64
}

func (circle *Circle) Area() float64 {
	return math.Pi * circle.radius * circle.radius
}
