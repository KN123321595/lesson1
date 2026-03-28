package main

import (
	"fmt"
	"time"
)

// Два канала; продюсеры кладут строки с разной задержкой (один быстрее, другой медленнее).
// Задача: прочитать оба сообщения в порядке готовности каналов (кто первый положил данные),
// а не в фиксированном порядке «сначала ch1, потом ch2».

func main() {
	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(50 * time.Millisecond)
		ch1 <- "from ch1"
	}()
	go func() {
		time.Sleep(10 * time.Millisecond)
		ch2 <- "from ch2"
	}()

	fmt.Println(<-ch1)
	fmt.Println(<-ch2)
}
