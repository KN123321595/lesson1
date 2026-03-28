package main

import (
	"fmt"
	"sync"
	"time"
)

// Many jobs: one goroutine per job works but does not limit concurrency.
// Refactor to a fixed worker pool (e.g. 3 workers) processing jobs from a channel.
func main() {
	const jobs = 20
	var wg sync.WaitGroup

	for j := 0; j < jobs; j++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			time.Sleep(20 * time.Millisecond)
			fmt.Println("job", id, "done")
		}(j)
	}
	wg.Wait()
}
