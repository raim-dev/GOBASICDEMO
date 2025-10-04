package main

import (
	"fmt"
)

func main() {
	// i := 0
	// for i < 10 {
	// 	i++
	// 	fmt.Println("incrementing... i to", i)
	// 	time.Sleep(time.Second)
	// }
	// fmt.Println(i)

	// for j := 0; j < 10; j++ {
	// 	fmt.Println("Printing ... j", j)
	// 	time.Sleep(time.Second)
	// }

	// names := []string{"Lucas", "Rai", "Vanessa"}
	// for index, element := range names {
	// 	fmt.Println(index, element)
	// }

	// for index, char := range "WORDS" {
	// 	fmt.Println(index, string(char))
	// }

	// maps := map[string]string{
	// 	"name":    "Paula",
	// 	"country": "Guiné-Bissau",
	// }

	// for key, value := range maps {
	// 	fmt.Println(key, value)
	// }

	type user struct {
		name string
		age  uint
	}

	u1 := user{"Rai1", 20}
	u2 := user{"Rai2", 30}
	u3 := user{"Rai3", 40}

	users := []user{u1, u2, u3}

	for _, value := range users {

		fmt.Println(value.name, value.age)
	}

}
