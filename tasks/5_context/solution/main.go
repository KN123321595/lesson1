package main

import (
	"context"
	"fmt"
	"time"
)

// Context используется для управления жизненным циклом горутин, для передачи данных между горутинами
// Context.Background() - это корневой контекст, Context.TODO() - используется редко в случае когда пока не знаешь какой контекст использовать
// WithCancel дает ctx и cancel, при вызове cancel канал ctx.Done() закрывается, это сигнал для горутины, что ей нужно завершить работу
// WithTimeout дает ctx и cancel, если время истекает, то канал ctx.Done() закрывается
// WithDeadline дает возможность проверить задан ли дедлайн, и если не задан, то задать его

// Для передачи данных используется context.WithValue. Его можно использовать для передачи таких данных как токены, id пользователя, etc.

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		for i := 0; i < 100; i++ {
			select {
			case <-ctx.Done():
				fmt.Println("worker stopped:", ctx.Err())
				return
			case <-time.After(50 * time.Millisecond):
				fmt.Println("work step", i)
			}
		}
	}()

	time.Sleep(200 * time.Millisecond)
	fmt.Println("main: cancel context")
	cancel()
	time.Sleep(100 * time.Millisecond)
}
