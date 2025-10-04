package main

import "fmt"

func daysOfWeeks(num int) string {
	switch num {
	case 0:
		return "Sunday"
	case 1:
		return "Monday"
	case 2:
		return "Tuesday"
	case 3:
		return "Wednesday"
	case 4:
		return "Thrusday"
	case 5:
		return "Friday"
	case 6:
		return "Saturday"
	default:
		return "number invalid"
	}

}

func main() {
	fmt.Println("Switch.....")

	var number_day int = 6
	fmt.Println(daysOfWeeks(number_day))
}
