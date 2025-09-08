package main

import "fmt"

// A variadic function which can take varying number of values of a same type
func sum(nums ...int) (int, []int) {
	sum := 0
	for _, n := range nums {
		sum = sum + n
	}
	return sum, nums
}

func main() {
	arr := []int{2, 3, 4, 5}
	sum, original_arr := sum(arr...)
	fmt.Println(sum, original_arr)
}
