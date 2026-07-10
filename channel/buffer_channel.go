package main

import (
	"fmt"
	"time"
)

func logger(logChan chan string) {
	for msg := range logChan {
		fmt.Println("LOG:", msg)
		time.Sleep(time.Second)
	}
}

func runBuffer() {
	logChan := make(chan string, 5)
	go logger(logChan)

	logChan <- "Like post"
	logChan <- "User login"
	logChan <- "Create post"

	time.Sleep(5 * time.Second)
}
