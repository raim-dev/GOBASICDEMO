package main

import (
	"fmt"
	"math"
)

type form interface {
	area() float64
}

func calculateArea(f form) {
	fmt.Printf("The area of, form is %0.2f\n", f.area())
}

type rectangle struct {
	length float64
	widgth float64
}

func (r rectangle) area() float64 {
	return r.length * r.widgth
}

type circle struct {
	radius float64
}

func (c circle) area() float64 {
	return math.Pi * (c.radius * c.radius)
}

func main() {
	r := rectangle{10, 5}
	calculateArea(r)

	c := circle{3}
	calculateArea(c)
}
