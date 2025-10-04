package main

import "fmt"

func sum(n1 int8, n2 int8) int8 {
	return n1 + n2
}

func calculations(n1, n2 int8) (int8, int8) {
	sums := n1 + n2
	subs := n1 - n2
	return sums, subs
}

func main() {
	sumNums := sum(10, 20)
	fmt.Println(sumNums)

	result := f("Call my function")
	fmt.Println(result)

	resultSums, _ := calculations(10, 20)
	fmt.Println(resultSums)
}

var f = func(str string) string {
	fmt.Println(str)
	return str
}
