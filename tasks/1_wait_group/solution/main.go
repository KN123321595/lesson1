package main

import (
	"fmt"
	"sync"
)

// WaitGroup гарантирует, что main дождётся всех горутин перед выходом.
// Передача i в go func(i int) делает значение явным (не зависит от семантики цикла; до Go 1.22
// замыкание без аргумента часто печатало одно и то же значение i).

func main() {
	var wg sync.WaitGroup

	for i := 0; i < 5; i++ {
		wg.Add(1)

		go func(i int) {
			defer wg.Done() // обязательно нужно освобождать WaitGroup, иначе программа зависнет
			fmt.Println(i)
		}(i)
	}

	wg.Wait()
}
