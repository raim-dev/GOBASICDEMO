package main

import "fmt"

func namedReturn(n1, n2 int) (sum int, sub int) {
	sum = n1 + n2
	sub = n1 - n2
	return
}

func argsParameters(nums ...int) int {
	total := 0
	for _, value := range nums {
		total += value
	}
	return total

}

func fibonacci(num uint) uint {
	if num <= 1 {
		return num
	}

	return fibonacci(num-1) + fibonacci(num-2)
}

func main() {
	// resultSum, resultSub := namedReturn(10, 20)
	// fmt.Println(resultSum, resultSub)

	// totalNumbers := argsParameters(1, 2, 3, 4, 5, 6, 7)
	// fmt.Println(totalNumbers)

	// r := func(text string) string {
	// 	return fmt.Sprintf("Received -> %s", text)
	// }("executing anonimous function")

	// fmt.Println(r)

	//recursion
	//fibonacciResul := fibonacci(10)
	num := uint(10)
	for i := uint(0); i < num; i++ {
		fmt.Println(fibonacci(i))
	}
}
