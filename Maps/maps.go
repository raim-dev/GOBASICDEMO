package main

import (
	"fmt"
)

func main() {
	maps := map[string]string{
		"name": "rai",
		"last": "mendes",
	}
	fmt.Println(maps["name"])
	maps2 := map[string]map[string]string{
		"user": {
			"name":  "rai",
			"medle": "lucas",
		},
		"login": {
			"passowrd": "123",
			"email":    "test@gmail.com",
		},
	}

	//fmt.Println(maps["name"])
	fmt.Println(maps2)
	delete(maps2, "user")
	fmt.Println(maps2)
	maps2["sign"] = map[string]string{
		"Vanessa": "Escorpião",
	}
	fmt.Println(maps2)

}
