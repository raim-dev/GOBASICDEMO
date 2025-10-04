package main

import (
	"errors"
	"fmt"
)

func main() {
	var num1 uint = 100
	var num2 int16 = 1000

	//alias for int32
	var num3 rune = 2000

	//alias for int8
	var num4 byte = 123

	fmt.Println(num1)
	fmt.Println(num2)
	fmt.Println(num3)
	fmt.Println(num4)

	//float

	var floatNum1 float32 = 10.2
	fmt.Println(floatNum1)

	var floatNum2 float64 = 1000.900
	fmt.Println(floatNum2)

	// string
	var str = "string"
	str2 := "string2"
	fmt.Println(str)
	fmt.Println(str2)

	// char
	char := 'B'
	fmt.Println(char)

	var text bool
	fmt.Println(text)

	var err error = errors.New("new error")
	fmt.Println(err)
}
