package main

import (
	"fmt"
	"reflect"
)

func main() {
	fmt.Println("Arrays...")

	var ints [5]int
	ints[0] = 41
	fmt.Println(ints)

	ints2 := [...]int{1, 2, 3}

	fmt.Println(ints2)

	strings := [5]string{"position0", "position1", "position3", "position4", "position5"}
	fmt.Println(strings)

	slices := []int{1, 2, 3, 4, 5, 6, 7, 8, 10}

	fmt.Println(slices)

	slices = append(slices, 11)

	fmt.Println(slices)

	slice := strings[1:3]

	fmt.Println(slice)

	strings[2] = "position3 change"

	fmt.Println(slice)

	fmt.Println(reflect.TypeOf(strings))
	fmt.Println(reflect.TypeOf(slices))

	// slice make

	fmt.Println("------ slice make -----")
	slicemaker := make([]float32, 2, 3)
	fmt.Println(slicemaker)

	slicemaker = append(slicemaker, 10)
	slicemaker = append(slicemaker, 20)
	slicemaker = append(slicemaker, 21)
	slicemaker = append(slicemaker, 22)
	slicemaker = append(slicemaker, 23)
	// slicemaker = append(slicemaker, 24)
	fmt.Println(slicemaker)

	fmt.Println(len(slicemaker))
	fmt.Println(cap(slicemaker))

	slicem2 := make([]float32, 5)
	fmt.Println(slicem2)
	slicem2 = append(slicem2, 10)
	fmt.Println(len(slicem2))
	fmt.Println(cap(slicem2))

}
