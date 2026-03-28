package main

import (
	"fmt"
	"sync"
	"time"
)

// Worker pool - это паттерн, который огриничивает количество одновременно работающих задач
// паттерн worker pool — несколько долгоживущих горутин читают из канала jobs
// и обрабатывают задачи по мере поступления. После отправки всех задач канал закрывают (close):
// range по закрытому каналу завершается, воркеры выходят из цикла. WaitGroup дожидается всех воркеров.

func main() {
	const (
		numJobs    = 20
		numWorkers = 3
	)

	jobs := make(chan int, numJobs)
	var wg sync.WaitGroup

	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for id := range jobs {
				time.Sleep(20 * time.Millisecond)
				fmt.Println("worker", w, "job", id, "done")
			}
		}()
	}

	for j := 0; j < numJobs; j++ {
		jobs <- j
	}

	close(jobs)

	wg.Wait()
}
