package main

import (
	"fmt"
	"time"
)

func doSomethingAsync(done chan bool) {
	fmt.Println("doSomethingAsync: start")
	fmt.Println("doSomethingAsync: doing some work")
	time.Sleep(2 * time.Second)
	done <- true
}

func main() {
	fmt.Println("main: start")
	d := make(chan bool)
	go doSomethingAsync(d)
	<-d // wait for a signal from channel "d"
	fmt.Println("main: end")

}
