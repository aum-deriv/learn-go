package main

import "fmt"

func main() {

	// a buffered channel is like a message queue which has an in-memory capacity of "n" data items
	// and each item can be accessed on after the other
	c := make(chan string, 2)

	c <- "1st message"
	c <- "2nd message"

	fmt.Println(<-c)
	fmt.Println(<-c)
}
