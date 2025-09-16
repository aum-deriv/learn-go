package main

import (
	"fmt"
	"time"
)

func person(name string, receiver <-chan string, sender chan<- string, done chan bool) {
	fmt.Println(name, "received:", <-receiver)
	fmt.Println(name, "sending:", "Hi from", name)
	if sender != nil {
		sender <- "Hi from " + name
	}

	<-done

}

func main() {
	fmt.Println("main: start")
	receiver1 := make(chan string)
	sender1 := make(chan string)
	done := make(chan bool)

	go person("1", receiver1, sender1, done)
	go person("2", sender1, nil, done)

	receiver1 <- "Hello from main"

	time.Sleep(3 * time.Second)

	done <- true
	fmt.Println("main: end")

}
