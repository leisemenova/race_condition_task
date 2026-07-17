package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	var counter int64
	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			atomic.AddInt64(&counter, 1)
		}()
	}
	wg.Wait()
	fmt.Println(counter)

	// Вариант с atomic подходит для простых атомарных операций над одним значением,
	// например для увеличения счётчика. Он не требует явной блокировки и обычно
	// имеет меньшие накладные расходы, чем Mutex.
	// Однако atomic менее универсален: если нужно атомарно изменить несколько
	// связанных значений или выполнить сложную последовательность действий,
	// предпочтительнее использовать Mutex.
}
