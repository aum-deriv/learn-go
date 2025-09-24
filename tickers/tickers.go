package main

import (
	"fmt"
	"time"
)

func main() {

	ticker := time.NewTicker(1 * time.Second)
	done := make(chan bool)

	go func() {
		fmt.Println("Ticker Started")
		for {
			select {
			case <-done:
				return
			case t := <-ticker.C:
				fmt.Println("Tick at", t)
			}
		}
	}()

	time.Sleep(5 * time.Second)
	ticker.Stop()

	done <- true
	fmt.Println("Ticker stopped")
}
