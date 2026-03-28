package main

import (
	"fmt"
	"sync"
)

// Пять горутин считают «результат» (индекс итерации). Нужно собрать все значения в main.
// Ниже — рабочий вариант без каналов: общий срез защищён mutex, завершение горутин — WaitGroup.
// Перепиши передачу значений через канал: горутины отправляют в канал, main читает (см. solution).

func main() {
	const n = 5
	var mu sync.Mutex
	var results []int
	var wg sync.WaitGroup

	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			mu.Lock()
			results = append(results, i)
			mu.Unlock()
		}(i)
	}

	wg.Wait()
	fmt.Println(results)
}
