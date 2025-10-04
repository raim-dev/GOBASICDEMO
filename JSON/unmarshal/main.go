package main

import (
	"encoding/json"
	"fmt"
	"log"
)

type person struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func main() {

	personJSON := `{"name":"Alice","age":30}`

	var p person

	if err := json.Unmarshal([]byte(personJSON), &p); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Name: %s, Age: %d\n", p.Name, p.Age)

	// This file is intentionally left empty.
}
