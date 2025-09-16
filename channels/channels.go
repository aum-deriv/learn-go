package main

import (
	"fmt"
)

func main() {

	fmt.Println("main: start")
	m := make(chan string)

	go func() { m <- "yo" }()

	fmt.Println("message received:", <-m)

	fmt.Println("main: end")
}
