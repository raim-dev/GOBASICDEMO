package main

import "fmt"

type person struct {
	name    string
	age     int8
	address address
}

type address struct {
	street string
	number int8
}

func main() {
	fmt.Println("struct...")

	var address = address{"downtown", 100}

	var u = person{}
	var p1 = person{"Raimundo", 35, address}
	var p2 = person{name: "Raimundo Mendes"}
	u.name = "Rai"
	u.age = 50
	fmt.Println(u)
	fmt.Println(p1)
	fmt.Println(p2)
}
