package main

import (
	"fmt"
	"time"
)

func thisGonnaRun(method string) {
	fmt.Println("thisGonnaRun: I ran", method)
	time.Sleep(time.Second)
	fmt.Println("thisGonnaRun: I ran again", method)
}

func main() {
	fmt.Println("main: start")
	thisGonnaRun("directly")

	go thisGonnaRun("concurrently")

	go func() {
		time.Sleep(500 * time.Millisecond)
		fmt.Println("main: I am another concurrent process")
	}()

	time.Sleep(3 * time.Second)
	fmt.Println("main: done")
}
