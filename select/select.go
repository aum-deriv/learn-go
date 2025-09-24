package main

import (
	"fmt"
	"time"
)

func main() {
	c1 := make(chan string)
	c2 := make(chan string)

	fmt.Println("main: start")

	go func() {
		time.Sleep(time.Second)
		c1 <- "first routine"
	}()

	go func() {
		time.Sleep(2 * time.Second)
		c2 <- "second routine"
	}()

	for range 2 {
		select {
		case m1 := <-c1:
			fmt.Println("received from", m1)
		case m2 := <-c2:
			fmt.Println("received from", m2)
		}
	}

	fmt.Println("main: end")
}
