package main

import (
	"fmt"
	"time"
)

// unbuffered channel
func run() {
	ch := make(chan int)

	go func() {
		defer close(ch)
		ch <- 10
		ch <- 20
		ch <- 30
	}()

	for value := range ch {
		fmt.Println(value)
	}

	time.Sleep(1 * time.Second)
}

func main() {
	runWaitGroup()
}
