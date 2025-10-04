package main

import "fmt"

func main() {
	sum := 10 + 10
	sub := 20 - 10
	div := 20 / 2
	mult := 2 * 10
	mod := 4 % 2

	fmt.Println(sum, sub, div, mult, mod)

	var num1 int16 = 20
	var num2 int32 = 20

	somNum := int32(num1) + num2

	fmt.Println(somNum)

	fmt.Println(true || false)
	fmt.Println(false || true)

}
