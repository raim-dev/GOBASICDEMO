package main

import "fmt"

func main() {
	fmt.Println("If/Else")

	number := -1
	if number < 5 {
		fmt.Println("Number is less than 5")
	} else {
		fmt.Println("Number is greater or iquals 5")
	}
	if otherNumber := number; otherNumber < 0 {
		fmt.Println("Other number is less than ZERO")
	} else {
		fmt.Println("Other number is greater than ZERO")

	}
}
