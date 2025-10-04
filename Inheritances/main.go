package main

import "fmt"

type person struct {
	firstName string
	lastName  string
	age       uint
}

type student struct {
	person
	course string
	grade  float32
}

func main() {
	fmt.Println("Inheritance....")

	p := person{"Rai", "Per", 20}
	fmt.Println(p)

	s := student{p, "Algorithm", 9.8}

	fmt.Println(s.grade)
}
