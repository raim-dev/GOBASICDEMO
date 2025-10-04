package main

import (
	"fmt"
	"math"
)

func generic(interf interface{}) {
	fmt.Println(interf)
}

func main() {
	generic("I am generic")
	generic(true)
	generic(123)

	fmt.Println("any anything", 1234, true, math.Abs(5/2))

	maps := map[interface{}]interface{}{
		1:      "one",
		"tow":  2,
		"bool": true,
	}

	fmt.Println(maps)
}
