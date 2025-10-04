package forms

import (
	"math"
)

type Form interface {
	area() float64
}

type Rectangle struct {
	Length float64
	Widgth float64
}

func (r Rectangle) area() float64 {
	return r.Length * r.Widgth
}

type Circle struct {
	radius float64
}

func (c Circle) area() float64 {
	return math.Pi * (c.radius * c.radius)
}
