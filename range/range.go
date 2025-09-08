package main

import "fmt"

func main() {

	// range on map

	var data = map[string]any{
		"name": "aum",
		"age":  24,
	}

	fmt.Println("----Iterate over keys and values")
	for key, value := range data {
		fmt.Println("Key -", key, "Value -", value)
	}

	fmt.Println("----Iterate over just keys")
	for key := range data {
		fmt.Println(key)
	}
}
