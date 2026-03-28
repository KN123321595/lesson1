package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		for i := 0; i < 100; i++ {
			select {
			case <-ctx.Done():
				fmt.Println("worker stopped:", ctx.Err())
				return
			case <-time.After(50 * time.Millisecond):
				fmt.Println("work step", i)
			}
		}
	}()

	time.Sleep(200 * time.Millisecond)
	fmt.Println("main: cancel context")
	cancel()
	time.Sleep(100 * time.Millisecond)
}
