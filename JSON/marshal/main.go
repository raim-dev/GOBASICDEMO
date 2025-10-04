package main

import (
	"encoding/json"
	"fmt"
)

type person struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func GetPerson() person {
	return person{
		Name: "Alice",
		Age:  30,
	}
}

// func GetPeople() []person {
// 	return []person{
// 		{Name: "Alice", Age: 30},
// 		{Name: "Bob", Age: 25},
// 	}
// }

// func GetPersonMap() map[string]person {
// 	return map[string]person{
// 		"person1": {Name: "Alice", Age: 30},
// 		"person2": {Name: "Bob", Age: 25},
// 	}
// }

// func GetNestedPerson() map[string]map[string]person {
// 	return map[string]map[string]person{
// 		"group1": {
// 			"person1": {Name: "Alice", Age: 30},
// 			"person2": {Name: "Bob", Age: 25},
// 		},
// 		"group2": {
// 			"person3": {Name: "Charlie", Age: 35},
// 			"person4": {Name: "Diana", Age: 28},
// 		},
// 	}
// }

// func GetPersonListMap() []map[string]person {
// 	return []map[string]person{
// 		{
// 			"person1": {Name: "Alice", Age: 30},
// 			"person2": {Name: "Bob", Age: 25},
// 		},
// 		{
// 			"person3": {Name: "Charlie", Age: 35},
// 			"person4": {Name: "Diana", Age: 28},
// 		},
// 	}

//}

func main() {
	personJSON, err := json.Marshal(GetPerson())
	if err != nil {
		fmt.Println("Error marshaling person:", err)
		return
	}
	fmt.Println(string(personJSON))

}
