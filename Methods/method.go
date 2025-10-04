package main

import "fmt"

type user struct {
	name string
	age  uint8
}

func (u user) salve() {
	fmt.Printf("User %s, saved sucessfuly \n", u.name)
}

func (u user) isAdult() bool {
	return u.age >= 18
}

func (u *user) birthday() {
	u.age++
}

func main() {
	u := user{"Rai", 17}
	u.salve()
	u.birthday()
	isAdultUser := u.isAdult()
	fmt.Println(isAdultUser)
}
