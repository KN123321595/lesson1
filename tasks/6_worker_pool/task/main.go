package main

import (
	"fmt"
	"sync"
	"time"
)

// Много задач: на каждую задачу создаётся отдельная горутина — конкуренция не ограничена.
// Перепиши на фиксированное число воркеров (например, 3), которые забирают номера задач из канала.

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
