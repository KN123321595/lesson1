package main

import "fmt"

// Five goroutines send values into a channel. Fix the closure bug so each
// sent value matches the loop index (0..4), then print received values.
func main() {
	ch := make(chan int)
	for i := 0; i < 5; i++ {
		go func() {
			ch <- i
		}()
	}
	for j := 0; j < 5; j++ {
		fmt.Println(<-ch)
	}
}
