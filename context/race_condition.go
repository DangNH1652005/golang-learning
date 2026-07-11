package main

import (
	"fmt"
	"sync"
)

// reace contidion xay ra khi nhieu goroutine truy cap va sua doi
// cung mot tai nguyen va khong duong bo hoa
// ket qua co the khong xac dinh
func raceCondition() {
	tokens := 0
	var wg sync.WaitGroup
	var mu sync.Mutex

	for i := 1; i <= 1000; i++ {
		wg.Add(1)
		go func() {
			mu.Lock()
			tokens++
			mu.Unlock()

			wg.Done()
		}()
	}
	wg.Wait()
	fmt.Println(tokens)
}
