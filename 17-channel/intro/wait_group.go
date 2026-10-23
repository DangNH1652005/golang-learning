package main

import (
	"fmt"
	"sync"
	"time"
)

func task(id int, ch chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("Task %d start\n", id)
	time.Sleep(1 * time.Second)
	ch <- fmt.Sprintf("Task %d end\n", id)
	ch <- fmt.Sprintf("Ending tash %d \n", id)
}

func runWaitGroup() {
	start := time.Now()
	var wg sync.WaitGroup
	ch := make(chan string)

	for i := 1; i <= 4; i++ {
		wg.Add(1)
		go task(i, ch, &wg)
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	for value := range ch {
		fmt.Print(value)
	}

	fmt.Println("Total time: ", time.Since(start))
}
