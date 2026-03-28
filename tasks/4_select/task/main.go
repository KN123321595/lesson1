package main

import (
	"fmt"
	"time"
)

// Two producers send to ch1 and ch2 with different delays. Receive both
// messages in arrival order using select (sequential reads are wrong here).
func main() {
	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(50 * time.Millisecond)
		ch1 <- "from ch1"
	}()
	go func() {
		time.Sleep(10 * time.Millisecond)
		ch2 <- "from ch2"
	}()

	fmt.Println(<-ch1)
	fmt.Println(<-ch2)
}
