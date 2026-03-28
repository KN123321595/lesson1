package main

import (
	"fmt"
	"sync"
)

// тут показан пример Race Condition
// когда несколько горутин одновременно изменяют (читать можно) одну и ту же переменную
// mutex используется для синхронизации доступа к переменной
// еще есть RWMutex, который используется для синхронизации доступа к переменной в режиме чтения и записи

var counter int

func main() {
	var mu sync.Mutex
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()
			mu.Lock()
			counter++
			mu.Unlock() // обязательно нужно освобождать mutex
		}()
	}

	wg.Wait()
	fmt.Println(counter)
}
