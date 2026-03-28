package main

import (
	"fmt"
	"time"
)

// Решение: select ждёт сразу несколько операций с каналами; выполняется тот case, который готов первым. 
// 
// Select выбирает первый готовый case и выполняет его. Если ничего не готово, то блокируется и ожидает
// Default выполняется если нет готовых case, делает select неблокирующим
// Если готовых case несколько, то выбирается случайный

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

	for i := 0; i < 2; i++ {
		select {
		case msg := <-ch1:
			fmt.Println(msg)
		case msg := <-ch2:
			fmt.Println(msg)
		}
	}
}
