package main

import "fmt"

var days = []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}

func setDay() func(int) {
	today := days[0]
	fmt.Println("Today is day", 0, ":", today)

	return func(count int) {
		today = days[count]
		fmt.Println("Day set to", count, ":", today)
	}
}

func main() {
	day_setter := setDay()
	day_setter(3)
	day_setter(6)
}
