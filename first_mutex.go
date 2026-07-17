package main

import (
	"fmt"
	"sync"
)

func main() {
	var mu sync.Mutex
	var count int
	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			count++
			mu.Unlock()
		}()
	}
	wg.Wait()
	fmt.Println(count)
	// Вариант с sync.Mutex подходит, когда нужно защитить общий ресурс
	// или выполнить несколько операций как одну критическую секцию.
	// Mutex прост и универсален, но при большом количестве горутин
	// может снижать производительность из-за конкуренции за блокировку.
	// Для простого увеличения одного счётчика atomic обычно эффективнее.
}
