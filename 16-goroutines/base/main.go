package main

import (
	"fmt"
	"sync"
	"time"
)

func task(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("Task %d start\n", id)
	time.Sleep(1 * time.Second)
	fmt.Printf("Task %d end\n", id)
}

// func runSequential() {
// start := time.Now()
//	task(1)
//	task(2)
//	task(3)
//	task(4)
//	time.Sleep(2 + time.Second)
//	fmt.Println("Total time completed:", time.Since(start))
// }

func runConcurrent() {
	start := time.Now()
	var wg sync.WaitGroup

	for i := 1; i <= 4; i++ {
		wg.Add(1)
		go task(i, &wg)
	}
	wg.Wait()
	fmt.Println("Total time completed:", time.Since(start))
}

func main() {
	runConcurrent()
}
