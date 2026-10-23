package main

import (
	"fmt"
	"time"
)

// millisecond = 1/1000

func printNumbers() {
	for i := 1; i <= 5; i++ {
		fmt.Println(i)
		time.Sleep(500 * time.Millisecond) // 0.5s
	}
}

func printLetter() {
	for i := 'A'; i <= 'E'; i++ {
		fmt.Printf("%c\n", i)
		time.Sleep(500 * time.Millisecond)
	}
}

func main() {
	go printNumbers()
	go printLetter()
	fmt.Println("Main function finished")
	time.Sleep(5000 * time.Millisecond)
}
