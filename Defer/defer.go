package main

import "fmt"

func calculateGrade(grade1, grade2 float32) bool {
	defer fmt.Println("The student pass?")
	fmt.Println("calculate medterm grade....")
	avg := (grade1 + grade2) / 2
	if avg >= 6 {
		return true
	}

	return false
}

func main() {
	fmt.Println(calculateGrade(5, 5))

}
