package main

import "fmt"

// unbuffer channel

func calculateSum(ch chan int) {
	sum := 0
	for i := 1; i <= 10; i++ {
		sum += i
	}

	ch <- sum
}

func main() {
	ch := make(chan int)
	go calculateSum(ch)
	result := <-ch
	fmt.Println(result)
}
