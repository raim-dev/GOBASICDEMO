package main

import "fmt"

func main() {
	fmt.Println("Pointers...")
	var variable1 int = 10
	var variable2 int = variable1

	variable1++

	fmt.Println(variable1, variable2)

	var variable3 int
	var pontairo *int

	fmt.Println(variable3, pontairo)

	variable3 = 10
	pontairo = &variable3

	fmt.Println(variable3, pontairo)
}
