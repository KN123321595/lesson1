package main

import (
	"fmt"
	"time"
)

// Фоновая горутина долго крутит цикл с паузами.
// Задача: после того как main решит закончить (здесь — через ~200ms), корректно остановить воркер.
// В текущем виде у горутины нет сигнала остановки — она продолжит работу бесконтрольно до конца цикла или процесса.

func main() {
	go func() {
		for i := 0; i < 100; i++ {
			time.Sleep(50 * time.Millisecond)
			fmt.Println("work step", i)
		}
	}()

	time.Sleep(200 * time.Millisecond)
	fmt.Println("main: want to stop worker")
}
