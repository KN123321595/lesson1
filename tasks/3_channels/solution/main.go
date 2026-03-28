package main

import "fmt"

func main() {
	ch := make(chan int)
	for i := 0; i < 5; i++ {
		go func(i int) {
			ch <- i
		}(i)
	}
	for j := 0; j < 5; j++ {
		fmt.Println(<-ch)
	}
}
