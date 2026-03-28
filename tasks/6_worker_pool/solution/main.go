package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	const (
		numJobs    = 20
		numWorkers = 3
	)

	jobs := make(chan int, numJobs)
	var wg sync.WaitGroup

	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for id := range jobs {
				time.Sleep(20 * time.Millisecond)
				fmt.Println("worker", workerID, "job", id, "done")
			}
		}(w)
	}

	for j := 0; j < numJobs; j++ {
		jobs <- j
	}
	close(jobs)

	wg.Wait()
}
