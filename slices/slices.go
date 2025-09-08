package main

import "fmt"

func modSlice(in_slice []int) {
	in_slice[1] = 100
}

func main() {
	var slice0 = []int{1, 2, 3, 4, 5}
	fmt.Println("Slice 0:", slice0)
	slice1 := slice0[1:2]
	fmt.Println("Slice 1:", slice1)

	modSlice(slice0)
	fmt.Println("Slices after modSlice modifying 1th element to 100:")
	fmt.Println("Slice 0:", slice0)
	fmt.Println("Slice 1:", slice1)
}
