package main

import (
	"fmt"
	"time"
)

// Background work runs in a loop. Stop it when main decides to finish
// (here after ~200ms) — without context cancellation the goroutine keeps running.
func main() {
	go func() {
		for i := 0; i < 100; i++ {
			time.Sleep(50 * time.Millisecond)
			fmt.Println("work step", i)
		}
	}()

	time.Sleep(200 * time.Millisecond)
	fmt.Println("main: want to stop worker")
}
