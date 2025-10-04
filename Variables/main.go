package main

import "fmt"

func main() {
	var varieble1 string = "varieble 1"
	varieble2 := "varieble 2"

	var varieble3, varieble4 int = 1, 2

	fmt.Println(varieble1)
	fmt.Println(varieble2)

	fmt.Println(varieble3, varieble4)

	var (
		v5 = 5
		v6 = 6
	)

	fmt.Println(v5, v6)

	const constant = "contant"

	fmt.Println(constant)

	v5, v6 = v6, v5

	fmt.Println(v5, v6)

}
