package main

import "fmt"

func recoveryExecution() {
	if r := recover(); r != nil {
		fmt.Println("The execution was recovered")
	}

}

func calculateGrade(grade1, grade2 float32) bool {
	//defer fmt.Println("The student pass?")
	defer recoveryExecution()
	fmt.Println("calculate medterm grade....")
	avg := (grade1 + grade2) / 2
	if avg > 6 {
		return true
	} else if avg < 6 {
		return false
	}

	panic("The grade is in panic")
}

func main() {

	fmt.Println(calculateGrade(6, 6))

}
